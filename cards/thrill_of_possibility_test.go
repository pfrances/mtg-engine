package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestThrillOfPossibilityCastByCascadeHasItsCasterDiscardACard checks "As an additional cost to cast this spell, discard a card." of a Thrill of Possibility
// Bloodbraid Elf cascades into: its caster chooses the card as it is cast, the elf's cost paid.
func TestThrillOfPossibilityCastByCascadeHasItsCasterDiscardACard(t *testing.T) {
	t.Parallel()

	asked := new([]model.Action)
	mountain, forest := engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Forest"}
	g := mustGameChoosingAt(t, recordingChooser{asked: asked}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Bloodbraid Elf", "Grizzly Bears", "Hill Giant"}, Library: engine.NewLibrary("Island", "Plains", "Thrill of Possibility")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{mountain, mountain, forest, forest},
	})

	mustCastFromHandAndResolve(t, g)

	if !slices.Contains(*asked, model.ActionDiscard) {
		t.Errorf("the choices asked were for %v, want one of the card to discard", *asked)
	}
	if got := len(g.Graveyard(0)); got != 2 {
		t.Errorf("Graveyard(0) = %q, want the card discarded and Thrill of Possibility", names(g, g.Graveyard(0)))
	}
	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("Hand(0) = %q, want one card of the two held and the two drawn", names(g, g.Hand(0)))
	}
}
