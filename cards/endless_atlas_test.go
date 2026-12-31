package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestEndlessAtlasDrawsOnlyWithThreeLandsOfYoursWithTheSameName(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		third string
		may   bool
	}{
		{"Island", false}, // of the opponent
		{"Forest", true},
	} {
		third := engine.Permanent{Card: test.third}
		if !test.may {
			third.Owner, third.EnteredUnder = 1, 1
		}
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Endless Atlas"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Island"}, third},
		})

		err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Endless Atlas").ID, 0, engine.CastChoices{})

		if test.may && err != nil {
			t.Errorf("ActivateAbility() with three Forests returned unexpected error: %v", err)
		}
		if !test.may && !errors.Is(err, engine.ErrCantActivateNow) {
			t.Errorf("ActivateAbility() with two Forests and two Islands, one the opponent's = %v, want %v", err, engine.ErrCantActivateNow)
		}
	}
}
