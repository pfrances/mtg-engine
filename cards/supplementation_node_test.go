package cards_test

import (
	"testing"

	"mtg-engine/model"
)

func TestSupplementationNodeGrowsTheArtifactCreaturesThatDealCombatDamageToAPlayer(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Supplementation Node", "Grizzly Bears")

	for i, want := range []int{1, 0} {
		if o, _ := g.Object(g.Permanents(0)[i]); o.Counters.Of(model.CounterKindPlusOnePlusOne) != want {
			t.Errorf("%s has %d +1/+1 counters, want %d", o.Name, o.Counters.Of(model.CounterKindPlusOnePlusOne), want)
		}
	}
}
