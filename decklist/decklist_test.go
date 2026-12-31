package decklist_test

// Deck lists written in text, as the command that simulates them reads them (#608).

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/cards"
	"mtg-engine/decklist"
	"mtg-engine/engine"
	"mtg-engine/legality"
)

func mustCatalog(t *testing.T) *engine.Catalog {
	t.Helper()

	catalog, err := engine.NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	return catalog
}

// TestParseReadsTheCardsUnderEachHeader reads a card as many times as its line says, in the list its header names.
func TestParseReadsTheCardsUnderEachHeader(t *testing.T) {
	t.Parallel()

	const list = "Commander\r\n1 Thalia, Guardian of Thraben\r\n\r\nDeck\n  2 Plains  \n1 Sol Ring\n1 Plains\n\nSideboard\n1 Opt\n"

	got, err := decklist.Parse(strings.NewReader(list), mustCatalog(t))
	if err != nil {
		t.Fatalf("Parse() returned unexpected error: %v", err)
	}

	want := legality.Deck{
		Commanders: []string{"Thalia, Guardian of Thraben"},
		Main:       []string{"Plains", "Plains", "Sol Ring", "Plains"},
		Sideboard:  []string{"Opt"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Parse() mismatch (-want +got):\n%s", diff)
	}
}

// TestParseReadsACardWrittenWithBothItsNames reads a card a list names by its two faces as the catalog names it: by its front face (712.6a, 716.4),
// but for a split card, which has both names (709.4a). A card the catalog lacks is left as written, as are two names no card has together.
func TestParseReadsACardWrittenWithBothItsNames(t *testing.T) {
	t.Parallel()

	const list = "Deck\n1 Bonecrusher Giant // Stomp\n1 Sink into Stupor // Soporific Springs\n1 Archangel Avacyn // Avacyn, the Purifier\n1 Far // Away\n1 Fire // Ice\n" +
		"1 Counterspell // Black Lotus\n1 Bonecrusher Giant // Black Lotus\n"

	got, err := decklist.Parse(strings.NewReader(list), mustCatalog(t))
	if err != nil {
		t.Fatalf("Parse() returned unexpected error: %v", err)
	}

	want := []string{"Bonecrusher Giant", "Sink into Stupor", "Archangel Avacyn", "Far // Away", "Fire // Ice", "Counterspell // Black Lotus", "Bonecrusher Giant // Black Lotus"}
	if !slices.Equal(got.Main, want) {
		t.Errorf("Parse() main = %q, want %q", got.Main, want)
	}
}

// TestParseReadsAListThatBeginsWithAByteOrderMark, as some editors write a text file.
func TestParseReadsAListThatBeginsWithAByteOrderMark(t *testing.T) {
	t.Parallel()

	got, err := decklist.Parse(strings.NewReader("\ufeffDeck\n1 Plains\n"), mustCatalog(t))

	if err != nil || !slices.Equal(got.Main, []string{"Plains"}) {
		t.Errorf("Parse() = %+v, %v, want a deck of one Plains", got, err)
	}
}

// TestParseRefusesALineItCantRead names the line, as a line passed over would leave a deck other than the one written.
func TestParseRefusesALineItCantRead(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, list string }{
		{name: "a card before any header", list: "\n1 Plains\n"},
		{name: "no count", list: "Deck\nPlains\n"},
		{name: "a count of none", list: "Deck\n0 Plains\n"},
		{name: "a negative count", list: "Deck\n-1 Plains\n"},
		{name: "a count alone", list: "Deck\n4\n"},
		{name: "an unknown header", list: "Deck\nMaybeboard\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := decklist.Parse(strings.NewReader(tc.list), mustCatalog(t))

			if err == nil || !strings.Contains(err.Error(), "line 2") {
				t.Errorf("Parse(%q) error = %v, want one of line 2", tc.list, err)
			}
		})
	}
}
