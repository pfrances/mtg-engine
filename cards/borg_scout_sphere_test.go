package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestBorgScoutSphereDrawsAsItEntersAndGivesArtifactCreaturesFlyingOnceStationed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Borg Scout Sphere"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Command Subadjunct"}},
	})
	mustCastFromHandAndResolve(t, g)
	if got := names(g, g.Hand(0)); len(got) != 1 {
		t.Errorf("Hand(0) = %q, want the card drawn", got)
	}

	for _, tc := range []struct {
		charge int
		flies  bool
	}{{charge: 5}, {charge: 6, flies: true}} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Borg Scout Sphere", Counters: model.CountersOf(model.CounterKindCharge, tc.charge)}, {Card: "Command Subadjunct"}},
		})
		if o, _ := g.Object(g.Permanents(0)[1]); o.Keywords.Has(model.KeywordFlying) != tc.flies {
			t.Errorf("with %d charge counters, Command Subadjunct flies %v, want %v", tc.charge, !tc.flies, tc.flies)
		}
	}
}
