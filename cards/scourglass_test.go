package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestScourglassDestroysAllButArtifactsAndLandsOnlyDuringYourUpkeep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: []engine.Permanent{
			{Card: "Scourglass"}, {Card: "Sol Ring"}, {Card: "Forest"}, {Card: "Grizzly Bears"},
			{Card: "Serra Angel", Owner: 1, EnteredUnder: 1},
		},
	})
	scourglass := mustPermanentNamed(t, g, 0, "Scourglass").ID
	activate := func() error { return g.ActivateAbility(0, scourglass, 0, engine.CastChoices{}) }

	if err := activate(); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() in your main phase = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	mustPass(t, g, 1)
	if err := activate(); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() in the opponent's upkeep = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	if err := activate(); err != nil {
		t.Fatalf("ActivateAbility() in your upkeep returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Sol Ring", "Forest"}) {
		t.Errorf("Permanents(0) = %v, want the artifact and the land", got)
	}
	if got := g.Permanents(1); len(got) != 0 {
		t.Errorf("Permanents(1) = %v, want none", names(g, got))
	}
}
