package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMoonstoneLetsItsControllerPlayADiscardedCardUntilTheEndOfTheirNextTurn checks "Flying" and "Whenever you discard a card, you may exile that card from
// your graveyard. If you do, until the end of your next turn, you may play that card.".
func TestMoonstoneLetsItsControllerPlayADiscardedCardUntilTheEndOfTheirNextTurn(t *testing.T) {
	t.Parallel()

	const moonstone = "Moonstone, Harsh Mistress"
	for turn, want := range map[int]bool{3: true, 5: true, 7: false} {
		g := discardingTwo(t, engine.DefaultChooser{}, moonstone)
		if !mustPermanentNamed(t, g, 0, moonstone).Keywords.Has(model.KeywordFlying) {
			t.Errorf("%s doesn't have flying", moonstone)
		}
		mustPassTo(t, g, turn, model.StepPrecombatMain)

		if got := castableFromExile(t, g, "Grizzly Bears"); got != want {
			t.Errorf("turn %d: Grizzly Bears castable from exile = %t, want %t", turn, got, want)
		}
	}
}

// TestMoonstoneLeavesADeclinedCardInTheGraveyard checks the "may" of "you may exile that card".
func TestMoonstoneLeavesADeclinedCardInTheGraveyard(t *testing.T) {
	t.Parallel()

	g := discardingTwo(t, decliner{declined: []model.Action{model.ActionExile}}, "Moonstone, Harsh Mistress")

	if got := len(g.Exile()); got != 0 {
		t.Errorf("Exile() = %q, want none", names(g, g.Exile()))
	}
}
