package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUnexpectedWindfallDiscardsACardThenDrawsTwoAndCreatesTwoTreasures checks "As an additional cost to cast this spell, discard a card." and
// "Draw two cards and create two Treasure tokens.".
func TestUnexpectedWindfallDiscardsACardThenDrawsTwoAndCreatesTwoTreasures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Unexpected Windfall", "Grizzly Bears"}, lands("Mountain", 4)...))

	var choices engine.CastChoices
	choices.Paid = []model.ObjectID{mustInHand(t, g, "Grizzly Bears")}
	if err := g.CastSpell(0, mustInHand(t, g, "Unexpected Windfall"), choices); err != nil {
		t.Fatalf("CastSpell(0, Unexpected Windfall) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("Hand(0) = %q, want the two cards drawn", names(g, g.Hand(0)))
	}
	if got := len(g.Graveyard(0)); got != 2 {
		t.Errorf("Graveyard(0) = %q, want the card discarded and the spell", names(g, g.Graveyard(0)))
	}
	if got := permanentsCount(g, "Treasure Token"); got != 2 {
		t.Errorf("there are %d Treasure tokens, want 2", got)
	}

	alone := mustGameAt(t, mainPhase([]string{"Unexpected Windfall"}, lands("Mountain", 4)...))
	if err := alone.CastSpell(0, alone.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell() with no card to discard returned no error")
	}
}
