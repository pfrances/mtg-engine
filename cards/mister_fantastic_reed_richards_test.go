package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestMisterFantasticDrawsOnceForTokensEntering checks "Whenever one or more tokens you control enter, you may draw a card.": two tokens at once draw one card,
// a card entering draws none.
func TestMisterFantasticDrawsOnceForTokensEntering(t *testing.T) {
	t.Parallel()

	for spell, want := range map[string]int{"Lingering Souls": 1, "Grizzly Bears": 0} {
		g := mustGameAt(t, mainPhase([]string{spell}, with(lands("Plains", 3), "Mister Fantastic, Reed Richards", "Forest", "Forest")...))

		mustCast(t, g, spell)
		mustResolveStack(t, g)

		if got := handSize(g); got != want {
			t.Errorf("after %s, cards in hand = %d, want %d", spell, got, want)
		}
	}
}

// TestMisterFantasticMayLeaveTheCard checks the "may".
func TestMisterFantasticMayLeaveTheCard(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliningToDraw{}, mainPhase([]string{"Lingering Souls"}, with(lands("Plains", 3), "Mister Fantastic, Reed Richards")...))

	mustCast(t, g, "Lingering Souls")
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("cards in hand = %d, want 0", got)
	}
}

// TestMisterFantasticSeesNoTokenOfAnOpponents checks the "you control".
func TestMisterFantasticSeesNoTokenOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Lingering Souls", []string{"Plains", "Plains", "Plains"}, "Mister Fantastic, Reed Richards"))

	mustOpponentCastAndResolve(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("cards in hand = %d, want 0", got)
	}
}

// decliningToDraw declines every "may draw".
type decliningToDraw struct{}

func (decliningToDraw) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionDraw {
		return []int{}, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
