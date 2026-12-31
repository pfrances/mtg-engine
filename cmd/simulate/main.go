// Command simulate plays seeded games between deck lists, by the agent of package sim, and reports what each deck did in them (see [sim.Series]).
//
// Usage:
//
//	simulate [-format commander] [-games 100] [-seed 1] [-turns 80] [-permanents 200] [-json] deck.txt deck.txt ...
//
// Each file is a deck list as package decklist reads it, one a player, two or more. A deck with cards the catalog lacks is refused;
// one that breaks the deck construction rules of the format otherwise is played, and the report says which it breaks.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"mtg-engine/cards"
	"mtg-engine/decklist"
	"mtg-engine/engine"
	"mtg-engine/legality"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// formats are the formats a deck can be checked and played in, by the name the -format flag gives them.
var formats = map[string]legality.Format{ //nolint:gochecknoglobals // a read-only table
	"constructed": legality.Constructed,
	"limited":     legality.Limited,
	"commander":   legality.Commander,
	"brawl":       legality.Brawl,
	"standard":    legality.Standard,
	"pioneer":     legality.Pioneer,
	"modern":      legality.Modern,
	"legacy":      legality.Legacy,
	"vintage":     legality.Vintage,
	"pauper":      legality.Pauper,
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(os.Args[1:], os.Stdout); err != nil {
		logger.Error("simulating decks", "error", err)
		os.Exit(1) //nolint:forbidigo // main is the one place that exits
	}
}

// options are what the command line asks for.
type options struct {
	format     string
	games      int
	seed       uint64
	turns      int
	permanents int
	json       bool
	files      []string // the deck lists, one a player
}

func parseOptions(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("simulate", flag.ContinueOnError)
	flags.StringVar(&o.format, "format", "commander", "the format of the decks: constructed, limited, commander, brawl, standard, pioneer, modern, legacy, vintage or pauper")
	flags.IntVar(&o.games, "games", 100, "how many games to play, rounded up to a multiple of the number of decks")
	flags.Uint64Var(&o.seed, "seed", 1, "the seed of the first game, each next one having the next seed")
	flags.IntVar(&o.turns, "turns", 80, "the turn of the game after which it is left unfinished")
	flags.IntVar(&o.permanents, "permanents", 200, "a game with more permanents than this is left unfinished; 0 for no limit")
	flags.BoolVar(&o.json, "json", false, "write the report as JSON")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	o.files = flags.Args()
	return o, nil
}

// entrant is a deck of the simulation, as read from its file.
type entrant struct {
	file string
	deck legality.Deck
}

// name is what the report calls the deck: its file's name, without the extension.
func (e entrant) name() string {
	base := filepath.Base(e.file)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// run does what the command line asks, writing the report to stdout.
func run(args []string, stdout io.Writer) error {
	o, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil // the flags have written their help
	}
	if err != nil {
		return err
	}
	format, ok := formats[o.format]
	if !ok {
		return fmt.Errorf("reading the format: %q is none", o.format)
	}
	if len(o.files) < 2 {
		return fmt.Errorf("reading the decks: %d deck lists, a game takes 2 or more", len(o.files))
	}
	if o.permanents < 0 {
		return fmt.Errorf("reading the permanents: %d is negative, 0 is no limit", o.permanents)
	}
	catalog, err := engine.NewCatalog(cards.All()...)
	if err != nil {
		return fmt.Errorf("simulating: %v", err)
	}
	entrants, err := readEntrants(o.files, catalog)
	if err != nil {
		return err
	}
	decks, err := checkEntrants(format, entrants, catalog)
	if err != nil {
		return err
	}
	series := sim.Series{
		// each choice is made at once, so no game need keep what it takes to wait for one
		Config:  engine.Config{Format: format.Game(), Catalog: catalog, Unreplayable: true},
		Games:   o.games,
		Seed:    o.seed,
		Options: sim.PlayOptions{StopAfter: o.turns, MostPermanents: o.permanents},
	}
	for _, e := range entrants {
		series.Decks = append(series.Decks, engine.Deck{Commanders: e.deck.Commanders, Library: e.deck.Main})
	}
	report, err := series.Play()
	if err != nil {
		return fmt.Errorf("playing the games: %v", err)
	}
	r := newResults(o, report, decks)
	if o.json {
		return r.writeJSON(stdout)
	}
	return r.writeText(stdout)
}

// readEntrants reads the deck list of each file.
func readEntrants(files []string, catalog *engine.Catalog) ([]entrant, error) {
	entrants := make([]entrant, len(files))
	for i, file := range files {
		f, err := os.Open(file)
		if err != nil {
			return nil, fmt.Errorf("reading a deck list: %v", err)
		}
		defer f.Close()
		deck, err := decklist.Parse(f, catalog)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %v", file, err)
		}
		entrants[i] = entrant{file: file, deck: deck}
	}
	return entrants, nil
}

// checkEntrants checks each deck against the format and returns what the report says of it before any game.
// It returns an error for cards the catalog lacks, which names those of every deck.
func checkEntrants(format legality.Format, entrants []entrant, catalog *engine.Catalog) ([]deckResults, error) {
	decks := make([]deckResults, len(entrants))
	var lacking []string
	for i, e := range entrants {
		violations, err := legality.Check(format, e.deck, catalog)
		if err != nil {
			return nil, fmt.Errorf("checking %s: %v", e.file, err)
		}
		decks[i] = deckResults{Name: e.name(), File: e.file, lands: map[string]bool{}}
		for _, v := range violations {
			if v.Rule == "" { // the catalog's and no rule's: the cards it lacks
				lacking = append(lacking, fmt.Sprintf("%s: %s", e.file, quoted(v.Cards)))
				continue
			}
			decks[i].Violations = append(decks[i].Violations, violationText(v))
		}
		names := slices.Concat(e.deck.Commanders, e.deck.Main)
		slices.Sort(names)
		for _, name := range slices.Compact(names) {
			if values, ok := catalog.Card(name); ok && values.Types.Has(model.CardTypeLand) {
				decks[i].lands[name] = true
			}
			if missing := catalog.Missing(name); len(missing) > 0 {
				decks[i].PlayedInPart = append(decks[i].PlayedInPart, partlyPlayed{Card: name, Missing: missing})
			}
		}
	}
	if len(lacking) > 0 {
		return nil, fmt.Errorf("checking the decks: cards the catalog lacks: %s", strings.Join(lacking, "; "))
	}
	for _, e := range entrants { // what no game can start with, unlike the other rules a deck breaks
		if err := engine.CheckCommanders(format.Game(), e.deck.Commanders, catalog); err != nil {
			return nil, fmt.Errorf("checking the commanders of %s: %v", e.file, err)
		}
	}
	return decks, nil
}

// violationText says which rule, or which list of the format, the deck breaks, and with which cards.
func violationText(v legality.Violation) string {
	text := v.Rule + ": " + v.Reason
	if len(v.Cards) > 0 {
		text += " (" + quoted(v.Cards) + ")"
	}
	return text
}

// quoted lists the names, each quoted, as a card's name may hold a comma.
func quoted(names []string) string {
	q := make([]string, len(names))
	for i, name := range names {
		q[i] = fmt.Sprintf("%q", name)
	}
	return strings.Join(q, ", ")
}
