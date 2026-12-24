package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestType03BorgVesselMakesArtifactSpellsCheaperAndCreatesABorgForEachSpellOnceStationed(t *testing.T) {
	t.Parallel()

	// Eon Hub costs {5}, so {4}; Grizzly Bears, which isn't an artifact, still costs {1}{G}.
	for _, tc := range []struct {
		card    string
		forests int
		castErr bool
		created []string
	}{
		{card: "Eon Hub", forests: 4, created: []string{"Eon Hub", "Borg Token"}},
		{card: "Grizzly Bears", forests: 1, castErr: true},
	} {
		battlefield := []engine.Permanent{{Card: "Type-03 Borg Vessel", Counters: model.CountersOf(model.CounterKindCharge, 7)}}
		for range tc.forests {
			battlefield = append(battlefield, engine.Permanent{Card: "Forest"})
		}
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tc.card}}, {Life: 20}},
			Battlefield: battlefield,
		})

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})
		if (err != nil) != tc.castErr {
			t.Fatalf("CastSpell(0, %s) with %d Forests returned error %v, want an error: %v", tc.card, tc.forests, err, tc.castErr)
		}
		mustResolveStack(t, g)

		if got := names(g, g.Permanents(0))[1+tc.forests:]; !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(tc.created))) {
			t.Errorf("new permanents = %q, want %q", got, tc.created)
		}
	}
}

func TestType03BorgVesselLeavesAnOpponentsArtifactSpellsAtTheirCost(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Sol Ring"}}},
		Battlefield: []engine.Permanent{{Card: "Type-03 Borg Vessel"}},
	})

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Errorf("CastSpell(1, Sol Ring) with no land returned no error")
	}
}
