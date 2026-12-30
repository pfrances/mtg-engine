package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBitterReunionDiscardsACardToDrawTwo checks "When this enchantment enters, you may discard a card. If you do, draw two cards.".
func TestBitterReunionDiscardsACardToDrawTwo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		hand    []string
		chooser engine.Chooser
		cards   int
	}{
		{name: "discarded", hand: []string{"Bitter Reunion", "Island"}, cards: 2},
		{name: "declined", hand: []string{"Bitter Reunion", "Island"}, chooser: decliner{declined: []model.Action{model.ActionDiscard}}, cards: 1},
		{name: "nothing_to_discard", hand: []string{"Bitter Reunion"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, mainPhase(tc.hand, lands("Mountain", 2)...))

			if got := mustCastAndCount(t, g); got != tc.cards {
				t.Errorf("hand = %q, want %d cards", names(g, g.Hand(0)), tc.cards)
			}
		})
	}
}

// TestBitterReunionIsSacrificedToGiveYourCreaturesHaste checks "{1}, Sacrifice this enchantment: Creatures you control gain haste until end of turn.".
func TestBitterReunionIsSacrificedToGiveYourCreaturesHaste(t *testing.T) {
	t.Parallel()

	permanents := append(permanentsNamed("Bitter Reunion", "Mountain", "Hill Giant"), opponents("Grizzly Bears")...)
	g := mustGameAt(t, mainPhase(nil, permanents...))

	mustActivateAndResolve(t, g, "Bitter Reunion", 1)

	got := []bool{
		mustPermanentNamed(t, g, 0, "Hill Giant").Keywords.Has(model.KeywordHaste),
		mustPermanentNamed(t, g, 1, "Grizzly Bears").Keywords.Has(model.KeywordHaste),
	}
	if want := []bool{true, false}; !slices.Equal(got, want) {
		t.Errorf("haste of yours and of the opponent's = %v, want %v", got, want)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Bitter Reunion"}) {
		t.Errorf("Graveyard(0) = %q, want Bitter Reunion", got)
	}
	mustPassTo(t, g, g.Turn()+1, model.StepPrecombatMain)
	if mustPermanentNamed(t, g, 0, "Hill Giant").Keywords.Has(model.KeywordHaste) {
		t.Error("Hill Giant still has haste on the next turn")
	}
}
