package legality_test

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/legality"
)

// TestRule100_2a_AConstructedDeckHasAtLeastSixtyCards checks 100.2a: a constructed deck has no fewer than 60 cards, and no maximum (100.5).
func TestRule100_2a_AConstructedDeckHasAtLeastSixtyCards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cards     int
		sideboard int
		want      []found
	}{
		{cards: 59, want: []found{{Rule: "100.2a"}}},
		{cards: 50, sideboard: 10, want: []found{{Rule: "100.2a"}}},
		{cards: 60, want: nil},
		{cards: 61, want: nil},
		{cards: 200, want: nil},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%d_cards_and_%d_in_the_sideboard", tc.cards, tc.sideboard), func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Constructed, legality.Deck{Main: copies("Forest", tc.cards), Sideboard: copies("Forest", tc.sideboard)})

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Constructed, %d Forests and %d in the sideboard) mismatch (-want +got):\n%s", tc.cards, tc.sideboard, diff)
			}
		})
	}
}

// TestRule100_2a_AConstructedDeckHasNoMoreThanFourOfACardExceptBasicLands checks 100.2a: no more than four cards of a name, any number of basic lands.
func TestRule100_2a_AConstructedDeckHasNoMoreThanFourOfACardExceptBasicLands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		main []string
		want []found
	}{
		{name: "four_of_a_card", main: cardList(copies("Grizzly Bears", 4), copies("Forest", 56)), want: nil},
		{name: "five_of_a_card", main: cardList(copies("Grizzly Bears", 5), copies("Forest", 55)), want: []found{{Rule: "100.2a", Cards: []string{"Grizzly Bears"}}}},
		{name: "many_basic_lands", main: copies("Forest", 60), want: nil},
		{name: "five_of_a_nonbasic_land", main: cardList(copies("Ancient Tomb", 5), copies("Forest", 55)), want: []found{{Rule: "100.2a", Cards: []string{"Ancient Tomb"}}}},
		{name: "two_cards_over", main: cardList(copies("Grizzly Bears", 5), copies("Dismember", 5), copies("Forest", 50)), want: []found{{Rule: "100.2a", Cards: []string{"Grizzly Bears", "Dismember"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Constructed, legality.Deck{Main: tc.main})

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Constructed, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule100_4a_AConstructedSideboardHasNoMoreThanFifteenCards checks 100.4a: a sideboard has at most 15 cards, and the four-card limit counts the deck and the sideboard together.
func TestRule100_4a_AConstructedSideboardHasNoMoreThanFifteenCards(t *testing.T) {
	t.Parallel()

	main := cardList(copies("Grizzly Bears", 3), copies("Forest", 57))
	tests := []struct {
		name      string
		sideboard []string
		want      []found
	}{
		{name: "fifteen_cards", sideboard: copies("Forest", 15), want: nil},
		{name: "sixteen_cards", sideboard: copies("Forest", 16), want: []found{{Rule: "100.4a"}}},
		{name: "four_in_all", sideboard: []string{"Grizzly Bears"}, want: nil},
		{name: "five_in_all", sideboard: copies("Grizzly Bears", 2), want: []found{{Rule: "100.2a", Cards: []string{"Grizzly Bears"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Constructed, legality.Deck{Main: main, Sideboard: tc.sideboard})

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Constructed, a deck and a sideboard of %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule100_2a_ANamedFormatIsBuiltByTheRulesOfConstructed checks 100.2a and 100.4a for a deck of a format with a card list: at least 60 cards, no more than four of a card except basic lands,
// and a sideboard of at most 15.
func TestRule100_2a_ANamedFormatIsBuiltByTheRulesOfConstructed(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Forest": {"modern": "legal"},
		"Grizzly Bears": {"modern": "legal"}
	}`
	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "a_legal_deck", deck: legality.Deck{Main: cardList(copies("Grizzly Bears", 4), copies("Forest", 56)), Sideboard: copies("Forest", 15)}, want: nil},
		{name: "fifty_nine_cards", deck: legality.Deck{Main: copies("Forest", 59)}, want: []found{{Rule: "100.2a"}}},
		{name: "five_of_a_card", deck: legality.Deck{Main: cardList(copies("Grizzly Bears", 5), copies("Forest", 55))}, want: []found{{Rule: "100.2a", Cards: []string{"Grizzly Bears"}}}},
		{name: "a_sideboard_of_sixteen", deck: legality.Deck{Main: copies("Forest", 60), Sideboard: copies("Forest", 16)}, want: []found{{Rule: "100.4a"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, legality.Modern, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Modern, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule100_2b_ALimitedDeckHasAtLeastFortyCardsAndAnyDuplicates checks 100.2b: a limited deck has no fewer than 40 cards, with as many duplicates as the product holds,
// and a sideboard of any size (100.4b).
func TestRule100_2b_ALimitedDeckHasAtLeastFortyCardsAndAnyDuplicates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		main []string
		want []found
	}{
		{name: "thirty_nine_cards", main: copies("Forest", 39), want: []found{{Rule: "100.2b"}}},
		{name: "forty_cards", main: copies("Forest", 40), want: nil},
		{name: "duplicates", main: cardList(copies("Grizzly Bears", 10), copies("Forest", 30)), want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Limited, legality.Deck{Main: tc.main, Sideboard: copies("Grizzly Bears", 30)})

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Limited, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestCheckReportsEveryViolationAndUnknownCards checks the decision of #40: Check reports each violation found, not the first, and a card the catalog doesn't hold, which the engine would refuse (109.3).
func TestCheckReportsEveryViolationAndUnknownCards(t *testing.T) {
	t.Parallel()

	deck := legality.Deck{
		Main:      cardList(copies("Grizzly Bears", 5), copies("Forest", 10), copies("Not A Card", 2)),
		Sideboard: copies("Forest", 16),
	}

	got := mustCheck(t, legality.Constructed, deck)

	want := []found{{Rule: "", Cards: []string{"Not A Card"}}, {Rule: "100.2a"}, {Rule: "100.2a", Cards: []string{"Grizzly Bears"}}, {Rule: "100.4a"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Check(Constructed, a deck with four problems) mismatch (-want +got):\n%s", diff)
	}
}
