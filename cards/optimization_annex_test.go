package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestOptimizationAnnexPutsOneMoreChargeCounterOnItsControllersArtifacts(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		annex model.PlayerID
		want  int
	}{
		{name: "your Annex", annex: 0, want: 2},
		{name: "an opponent's Annex", annex: 1, want: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Sol Ring"}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Maturation Chamber"}, {Card: "Forest"}, {Card: "Optimization Annex", Owner: tt.annex, EnteredUnder: tt.annex},
				},
			})
			mustCastFromHandAndResolve(t, g)

			o, _ := g.Object(g.Permanents(0)[0])
			if got := o.Counters.Of(model.CounterKindCharge); got != tt.want {
				t.Errorf("charge counters on Maturation Chamber = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestOptimizationAnnexLeavesOtherKindsOfCountersAlone(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Supplementation Node", "Optimization Annex")

	o, _ := g.Object(g.Permanents(0)[0])
	if o.Counters.Of(model.CounterKindPlusOnePlusOne) != 1 || o.Counters.Of(model.CounterKindCharge) != 0 {
		t.Errorf("Supplementation Node has counters %v, want one +1/+1 counter only", o.Counters)
	}
}
