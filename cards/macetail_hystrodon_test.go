package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMacetailHystrodonCyclesFromHand checks "Cycling {3}": its owner pays {3}, discards it and draws a card.
func TestMacetailHystrodonCyclesFromHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Macetail Hystrodon"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}},
	})
	hystrodon := g.Hand(0)[0]

	if err := g.ActivateAbility(0, hystrodon, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != "Macetail Hystrodon" {
		t.Errorf("graveyard as the ability is on the stack = %v, want the discarded Hystrodon", got)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); len(got) != 1 || got[0] != "Island" {
		t.Errorf("hand = %v, want the card drawn, Island", got)
	}
}
