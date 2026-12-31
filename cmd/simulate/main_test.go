package main

// The command that simulates deck lists and prints what they did (#608).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mtg-engine/sim"
)

// lists writes each list to a file of its name and returns the files.
func lists(t *testing.T, named map[string]string) []string {
	t.Helper()

	dir := t.TempDir()
	var files []string
	for name, list := range named {
		file := filepath.Join(dir, name+".txt")
		if err := os.WriteFile(file, []byte(list), 0o600); err != nil {
			t.Fatalf("WriteFile() returned unexpected error: %v", err)
		}
		files = append(files, file)
	}
	slices.Sort(files)
	return files
}

// twoBasics are two decks of twenty basic lands, which the games of two turns are quick with.
func twoBasics(t *testing.T) []string {
	t.Helper()

	return lists(t, map[string]string{"mountains": "Deck\n20 Mountain\n", "forests": "Deck\n20 Forest\n"})
}

// line returns the first line of the output that holds the text, its fields separated by single spaces.
func line(t *testing.T, output, holding string) string {
	t.Helper()

	for l := range strings.Lines(output) {
		if strings.Contains(l, holding) {
			return strings.Join(strings.Fields(l), " ")
		}
	}
	t.Fatalf("the output has no line with %q:\n%s", holding, output)
	return ""
}

// TestRunPrintsWhatEachDeckDid plays two games of two turns between two decks: each is left unfinished, each deck draws fifteen of its lands, and a land, which is played and never cast (305.1),
// has no cast figure. A deck that breaks the rules of its format is played all the same, and the rules it breaks are printed.
func TestRunPrintsWhatEachDeckDid(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	err := run(append([]string{"-format", "constructed", "-games", "2", "-turns", "2"}, twoBasics(t)...), &out)
	if err != nil {
		t.Fatalf("run() returned unexpected error: %v", err)
	}

	output := out.String()
	for holding, want := range map[string]string{
		"2 games":    "2 games, seeds from 1; a game is left unfinished as turn 3 begins, or with more than 200 permanents.",
		"won 0 of 2": "won 0 of 2 (0.0%), lost 0, drawn 0, unfinished 2",
		"100.2a":     "100.2a: 20 cards, at least 60 needed",
		"Forest  ":   "Forest 20 15 - - 13 -",
		"Mountain  ": "Mountain 20 15 - - 13 -",
		"copies":     "card copies drawn cast by others in hand median first cast, own turn (game turn)",
	} {
		if got := line(t, output, holding); got != want {
			t.Errorf("the line with %q = %q, want %q", holding, got, want)
		}
	}
}

// TestRunTellsTwoListsOfOneFileNameApart calls each deck by its file's name and gives the file as it was given.
func TestRunTellsTwoListsOfOneFileNameApart(t *testing.T) {
	t.Parallel()

	decks := []string{lists(t, map[string]string{"deck": "Deck\n20 Mountain\n"})[0], lists(t, map[string]string{"deck": "Deck\n20 Forest\n"})[0]}
	var out strings.Builder
	if err := run(append([]string{"-format", "constructed", "-games", "2", "-turns", "2"}, decks...), &out); err != nil {
		t.Fatalf("run() returned unexpected error: %v", err)
	}

	for _, file := range decks {
		if want := "deck (" + file + ")\n"; !strings.Contains(out.String(), want) {
			t.Errorf("the output lacks %q:\n%s", want, out.String())
		}
	}
}

// TestRunSaysWhatLeftAGameUnfinished gives both limits a game is left at, the permanents' only if there is one: two decks of basic lands pass three permanents long before turn 81.
func TestRunSaysWhatLeftAGameUnfinished(t *testing.T) {
	t.Parallel()

	for permanents, want := range map[string]string{
		"3": "2 games, seeds from 1; a game is left unfinished as turn 81 begins, or with more than 3 permanents.",
		"0": "2 games, seeds from 1; a game is left unfinished as turn 81 begins.",
	} {
		var out strings.Builder
		if err := run(append([]string{"-format", "constructed", "-games", "2", "-permanents", permanents}, twoBasics(t)...), &out); err != nil {
			t.Fatalf("run() returned unexpected error: %v", err)
		}
		if got := line(t, out.String(), "seeds from"); got != want {
			t.Errorf("-permanents %s: header = %q, want %q", permanents, got, want)
		}
	}
}

// TestRunNamesTheFileOfADeckWhoseCommandersCantStartAGame names the list, a seat of the game meaning nothing to who wrote the lists (903.3).
func TestRunNamesTheFileOfADeckWhoseCommandersCantStartAGame(t *testing.T) {
	t.Parallel()

	for name, list := range map[string]string{
		"none":   "Deck\n20 Forest\n",
		"no_one": "Commander\n1 Sol Ring\nDeck\n20 Forest\n",
	} {
		decks := lists(t, map[string]string{"a": "Commander\n1 Thalia, Guardian of Thraben\nDeck\n20 Plains\n", name: list})
		err := run(append([]string{"-games", "2"}, decks...), &strings.Builder{})

		if err == nil || !strings.Contains(err.Error(), name+".txt") {
			t.Errorf("run() with the deck %q error = %v, want one naming %s.txt", name, err, name)
		}
	}
}

// TestRunPlaysDecksLedByAVehicleAndASpacecraft checks 903.3: decks listed under a legendary Vehicle and a legendary Spacecraft with a power and toughness box are played.
func TestRunPlaysDecksLedByAVehicleAndASpacecraft(t *testing.T) {
	t.Parallel()

	decks := lists(t, map[string]string{
		"vehicle":    "Commander\n1 Skysovereign, Consul Flagship\nDeck\n20 Forest\n",
		"spacecraft": "Commander\n1 Shuttlecraft Galileo\nDeck\n20 Plains\n",
	})
	if err := run(append([]string{"-games", "2"}, decks...), &strings.Builder{}); err != nil {
		t.Fatalf("run() returned unexpected error: %v", err)
	}
}

// TestRunNamesTheCardsPlayedInPart names a card the engine plays without some of its text, with what it lacks, as its figures are not the printed card's.
func TestRunNamesTheCardsPlayedInPart(t *testing.T) {
	t.Parallel()

	decks := lists(t, map[string]string{"charix": "Deck\n19 Island\n1 Charix, the Raging Isle\n", "forests": "Deck\n20 Forest\n"})
	var out strings.Builder
	if err := run(append([]string{"-format", "constructed", "-games", "2", "-turns", "2"}, decks...), &out); err != nil {
		t.Fatalf("run() returned unexpected error: %v", err)
	}

	if got := line(t, out.String(), "Charix, the Raging Isle:"); !strings.HasPrefix(got, "Charix, the Raging Isle: its activated ability") {
		t.Errorf("the line of Charix = %q, want what it is played without", got)
	}
}

// TestRunRefusesCardsTheCatalogLacks lists the cards of every deck the catalog doesn't hold, and plays nothing.
func TestRunRefusesCardsTheCatalogLacks(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	err := run(lists(t, map[string]string{
		"first":  "Deck\n20 Mountain\n1 Black Lotus\n",
		"second": "Deck\n20 Forest\n1 Ancestral Recall\n1 Time Walk\n",
	}), &out)

	if err == nil || !strings.Contains(err.Error(), `first.txt: "Black Lotus"`) || !strings.Contains(err.Error(), `second.txt: "Ancestral Recall", "Time Walk"`) {
		t.Errorf("run() error = %v, want the missing cards of both decks", err)
	}
	if out.Len() != 0 {
		t.Errorf("run() wrote %q, want nothing", out.String())
	}
}

// TestRunRefusesWhatItCantRead checks that each of these stops the command before any game.
func TestRunRefusesWhatItCantRead(t *testing.T) {
	t.Parallel()

	decks := twoBasics(t)
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "no deck", args: nil},
		{name: "one deck", args: decks[:1]},
		{name: "an unknown format", args: append([]string{"-format", "tiny"}, decks...)},
		{name: "a file that isn't there", args: []string{decks[0], decks[0] + ".missing"}},
		{name: "a list it can't read", args: lists(t, map[string]string{"a": "Mountain\n", "b": "Mountain\n"})},
		{name: "commanders in a format without them", args: append([]string{"-format", "constructed"}, lists(t, map[string]string{"a": "Commander\n1 Thalia, Guardian of Thraben\n", "b": "Deck\n20 Forest\n"})...)},
		{name: "no games", args: append([]string{"-format", "constructed", "-games", "0"}, decks...)},
		{name: "a negative number of permanents", args: append([]string{"-format", "constructed", "-permanents", "-1"}, decks...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			if err := run(tc.args, &out); err == nil {
				t.Errorf("run(%q) returned no error", tc.args)
			}
		})
	}
}

// TestRunWritesTheReportAsJSON has a program read what the text says.
func TestRunWritesTheReportAsJSON(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	if err := run(append([]string{"-format", "constructed", "-games", "2", "-turns", "2", "-json"}, twoBasics(t)...), &out); err != nil {
		t.Fatalf("run() returned unexpected error: %v", err)
	}

	var got struct {
		Games int
		Decks []struct {
			Name       string
			Unfinished int
			Cards      []sim.CardReport
		}
	}
	if err := json.Unmarshal([]byte(out.String()), &got); err != nil { //nolint:musttag // the report's keys are the names of the fields
		t.Fatalf("Unmarshal(%s) returned unexpected error: %v", out.String(), err)
	}
	if got.Games != 2 || len(got.Decks) != 2 || got.Decks[0].Name != "forests" || got.Decks[0].Unfinished != 2 || got.Decks[0].Cards[0].Drawn != 15 {
		t.Errorf("report = %+v, want two games, the deck of forests first, unfinished twice, its cards drawn fifteen times", got)
	}
}

// TestTextSaysWhatUnbalancesTheSeats prints a report no command can be made to give: games at fault, which count for no deck and so leave the decks unequally seated,
// by their seed, and three decks, whose neighbors the rotation of the seats never changes.
func TestTextSaysWhatUnbalancesTheSeats(t *testing.T) {
	t.Parallel()

	r := results{
		Games: 3, Seed: 7, Turns: 80,
		Decks:  []deckResults{{Name: "a"}, {Name: "b"}, {Name: "c"}},
		Faulty: []fault{{Seed: 8, Error: "the game panicked: boom\ngoroutine 1 [running]:"}},
	}
	var out strings.Builder
	if err := r.writeText(&out); err != nil {
		t.Fatalf("writeText() returned unexpected error: %v", err)
	}

	output := out.String()
	for holding, want := range map[string]string{
		"neighbors": "The decks sit in the same order around the table in every game: a deck's neighbors never change.",
		"unequally": "1 game stopped on a fault and counts for no deck, so the decks are unequally seated:",
		"seed 8":    "seed 8: the game panicked: boom",
		"a (":       "a ()",
		"no game":   "no game counts",
	} {
		if got := line(t, output, holding); got != want {
			t.Errorf("the line with %q = %q, want %q", holding, got, want)
		}
	}
	if strings.Contains(output, "goroutine") {
		t.Errorf("the output holds the stack of the panic:\n%s", output)
	}
}

// TestTextShowsTheWinningAndFirstCastTurns gives both turn numbers of the middle one of the wins and of the first casts, the player's own first,
// and the cast figures of a land that can be cast, as one with an adventure (716.3a).
func TestTextShowsTheWinningAndFirstCastTurns(t *testing.T) {
	t.Parallel()

	r := results{Games: 4, Decks: []deckResults{{
		Name: "a", File: "a.txt",
		Wins:   []sim.Turn{{Own: 9, Game: 33}, {Own: 6, Game: 22}, {Own: 12, Game: 47}},
		Losses: 1, Unfinished: 1,
		Cards: []sim.CardReport{
			{Name: "Sol Ring", Copies: 1, Drawn: 3, Cast: 2, InHand: 1, FirstCasts: []sim.Turn{{Own: 3, Game: 9}, {Own: 1, Game: 2}}},
			{Name: "Midgar, City of Mako", Copies: 1, Drawn: 2, Cast: 1, FirstCasts: []sim.Turn{{Own: 4, Game: 15}}},
		},
		lands: map[string]bool{"Midgar, City of Mako": true},
	}, {Name: "b"}}}
	var out strings.Builder
	if err := r.writeText(&out); err != nil {
		t.Fatalf("writeText() returned unexpected error: %v", err)
	}

	output := out.String()
	for holding, want := range map[string]string{
		"won":      "won 3 of 5 (60.0%), lost 1, drawn 0, unfinished 1",
		"median":   "median win: their turn 9 (turn 33 of the game)",
		"Sol Ring": "Sol Ring 1 3 2 0 1 turn 1 (2), in 2 games",
		"Midgar":   "Midgar, City of Mako 1 2 1 0 0 turn 4 (15), in 1 game",
	} {
		if got := line(t, output, holding); got != want {
			t.Errorf("the line with %q = %q, want %q", holding, got, want)
		}
	}
	if strings.Contains(output, "neighbors") {
		t.Errorf("the output speaks of the neighbors of two decks:\n%s", output)
	}
}

// TestRunAsksForHelpAsNoError checks that -h is not a failure.
func TestRunAsksForHelpAsNoError(t *testing.T) {
	t.Parallel()

	if err := run([]string{"-h"}, &strings.Builder{}); err != nil {
		t.Errorf("run(-h) error = %v, want none", err)
	}
}
