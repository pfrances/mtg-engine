package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestBondersEnclaveDrawsOnlyWithACreatureOfPower4OrGreaterOfYours(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		yours, theirs string
		may           bool
	}{
		{"Grizzly Bears", "Serra Angel", false},
		{"Serra Angel", "Grizzly Bears", true},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
			Battlefield: []engine.Permanent{
				{Card: "Bonders' Enclave"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"},
				{Card: test.yours}, {Card: test.theirs, Owner: 1, EnteredUnder: 1},
			},
		})

		err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Bonders' Enclave").ID, 1, engine.CastChoices{})

		if test.may {
			if err != nil {
				t.Fatalf("ActivateAbility() with your %s returned unexpected error: %v", test.yours, err)
			}
			mustResolveStack(t, g)
			if got := len(g.Hand(0)); got != 1 {
				t.Errorf("len(Hand(0)) = %d, want 1", got)
			}
		} else if !errors.Is(err, engine.ErrCantActivateNow) {
			t.Errorf("ActivateAbility() with your %s = %v, want %v", test.yours, err, engine.ErrCantActivateNow)
		}
	}
}
