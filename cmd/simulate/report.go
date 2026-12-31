package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"mtg-engine/sim"
)

// results are what the command reports: a [sim.Report] with what tells its decks apart.
type results struct {
	Games int    // the games played, the faulty ones included
	Seed  uint64 // of the first game
	Turns int    // the turn after which a game was left unfinished
	// Permanents is the number of permanents past which a game was left unfinished, 0 for no limit.
	Permanents int
	Decks      []deckResults
	Faulty     []fault
}

// deckResults are what the command reports of a deck: what it did ([sim.DeckReport]) and what was known of it before any game.
type deckResults struct {
	sim.DeckReport

	Name         string
	File         string
	Violations   []string // the deck construction rules of the format it breaks
	PlayedInPart []partlyPlayed

	lands map[string]bool // the names of its cards that are lands
}

// partlyPlayed is a card the engine plays without some of its text ([engine.Catalog.Missing]).
type partlyPlayed struct {
	Card    string
	Missing []string
}

// fault is a [sim.FaultyGame].
type fault struct {
	Seed  uint64
	Error string
}

// newResults returns the results of the report: decks holds what was known of each deck, in the order of the report's.
func newResults(o options, report sim.Report, decks []deckResults) results {
	r := results{Games: report.Games, Seed: o.seed, Turns: o.turns, Permanents: o.permanents, Decks: decks}
	for i := range r.Decks {
		r.Decks[i].DeckReport = report.Decks[i]
	}
	for _, f := range report.Faulty {
		r.Faulty = append(r.Faulty, fault{Seed: f.Seed, Error: f.Err.Error()})
	}
	return r
}

func (r results) writeJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r) //nolint:musttag // the report's keys are the names of the fields, sim's among them
}

// writeText writes the results for a person to read.
func (r results) writeText(w io.Writer) error {
	out := bufio.NewWriter(w) // keeps the first error of a write, which Flush returns
	fmt.Fprintf(out, "%s, seeds from %d; a game is left unfinished as turn %d begins", count(r.Games, "game"), r.Seed, r.Turns+1)
	if r.Permanents != 0 {
		fmt.Fprintf(out, ", or with more than %d permanents", r.Permanents)
	}
	fmt.Fprintln(out, ".")
	if len(r.Decks) > 2 {
		fmt.Fprintln(out, "The decks sit in the same order around the table in every game: a deck's neighbors never change.")
	}
	r.writeFaults(out)
	for _, d := range r.Decks {
		d.writeText(out)
	}
	return out.Flush()
}

// writeFaults writes the games at fault, by seed, each with the first line of its error: the JSON has the rest, as the stack of a panic.
func (r results) writeFaults(w io.Writer) {
	if len(r.Faulty) == 0 {
		return
	}
	verb := "counts"
	if len(r.Faulty) > 1 {
		verb = "count"
	}
	fmt.Fprintf(w, "%s stopped on a fault and %s for no deck, so the decks are unequally seated:\n", count(len(r.Faulty), "game"), verb)
	for _, f := range r.Faulty {
		first, _, _ := strings.Cut(f.Error, "\n")
		fmt.Fprintf(w, "  seed %d: %s\n", f.Seed, first)
	}
}

func (d deckResults) writeText(w io.Writer) {
	fmt.Fprintf(w, "\n%s (%s)\n", d.Name, d.File)
	if games := d.Games(); games == 0 {
		fmt.Fprintln(w, "  no game counts")
	} else {
		fmt.Fprintf(w, "  won %d of %d (%.1f%%), lost %d, drawn %d, unfinished %d\n",
			len(d.Wins), games, 100*float64(len(d.Wins))/float64(games), d.Losses, d.Draws, d.Unfinished)
	}
	if len(d.Wins) > 0 {
		win := median(d.Wins)
		fmt.Fprintf(w, "  median win: their turn %d (turn %d of the game)\n", win.Own, win.Game)
	}
	if len(d.Violations) > 0 {
		fmt.Fprintln(w, "  breaks the rules of the format:")
		for _, v := range d.Violations {
			fmt.Fprintf(w, "    %s\n", v)
		}
	}
	if len(d.PlayedInPart) > 0 {
		fmt.Fprintln(w, "  played in part, without:")
		for _, p := range d.PlayedInPart {
			fmt.Fprintf(w, "    %s: %s\n", p.Card, strings.Join(p.Missing, "; "))
		}
	}
	d.writeCards(w)
}

// writeCards writes what was done with each card of the deck, a line a name.
func (d deckResults) writeCards(w io.Writer) {
	width := len("card")
	for _, c := range d.Cards {
		width = max(width, utf8.RuneCountInString(c.Name))
	}
	const row = "  %-*s  %6s  %6s  %6s  %9s  %7s  %s\n"
	fmt.Fprintf(w, row, width, "card", "copies", "drawn", "cast", "by others", "in hand", "median first cast, own turn (game turn)")
	for _, c := range d.Cards {
		cast, byOthers := strconv.Itoa(c.Cast), strconv.Itoa(c.CastByOthers)
		if d.lands[c.Name] && c.Cast == 0 && c.CastByOthers == 0 { // a land is played, never cast (305.1)
			cast, byOthers = "-", "-"
		}
		first := "-"
		if len(c.FirstCasts) > 0 {
			turn := median(c.FirstCasts)
			first = fmt.Sprintf("turn %d (%d), in %s", turn.Own, turn.Game, count(len(c.FirstCasts), "game"))
		}
		fmt.Fprintf(w, row, width, c.Name, strconv.Itoa(c.Copies), strconv.Itoa(c.Drawn), cast, byOthers, strconv.Itoa(c.InHand), first)
	}
}

// median returns the middle one of the turns, the lower of two, ordered by the player's own turn and then the game's: one of them, so that both its numbers are of one game.
func median(turns []sim.Turn) sim.Turn {
	sorted := slices.SortedFunc(slices.Values(turns), func(a, b sim.Turn) int {
		return cmp.Or(cmp.Compare(a.Own, b.Own), cmp.Compare(a.Game, b.Game))
	})
	return sorted[(len(sorted)-1)/2]
}

// count returns the number with the noun, in the plural but for 1.
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}
