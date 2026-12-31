package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRealityShiftExilesACreatureWhoseControllerManifests checks "Exile target creature. Its controller manifests the top card of their library.":
// the controller of the creature manifests, who needn't be its owner.
func TestRealityShiftExilesACreatureWhoseControllerManifests(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Reality Shift"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Rest in Peace")},
		},
		Battlefield: []engine.Permanent{{Card: "Hill Giant", Owner: 0, EnteredUnder: 1}, {Card: "Island"}, {Card: "Island"}},
	})
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID

	mustCast(t, g, "Reality Shift", model.TargetObject(giant))
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Contains(got, "Hill Giant") {
		t.Errorf("Exile() = %q, want Hill Giant", got)
	}
	manifested := slices.DeleteFunc(g.Permanents(1), func(id model.ObjectID) bool {
		o, _ := g.Object(id)
		return !o.FaceDown
	})
	if len(manifested) != 1 || len(g.Library(1)) != 1 || len(g.Library(0)) != 2 {
		t.Fatalf("player 1 has %d face-down permanents, libraries of %d and %d, want one, 1 and 2", len(manifested), len(g.Library(1)), len(g.Library(0)))
	}
	if got := mustObject(t, g, manifested[0]).Power; got != 2 {
		t.Errorf("Power = %d, want 2", got)
	}
}
