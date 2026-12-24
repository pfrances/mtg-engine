package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSyndicateLiquidatorsPutsTwoCountersOnACreatureAsALandEnters checks "Landfall — Whenever a land you control enters, put two +1/+1 counters on target creature you control.":
// an opponent's creature isn't one to target.
func TestSyndicateLiquidatorsPutsTwoCountersOnACreatureAsALandEnters(t *testing.T) {
	t.Parallel()

	s := landfallStart("Syndicate Liquidators")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})
	var offered []string
	g := mustGameChoosingAt(t, seeingTargets{&offered}, s)

	mustPlayFirstAndResolve(t, g)

	slices.Sort(offered)
	if want := []string{"Hill Giant", "Syndicate Liquidators"}; !slices.Equal(offered, want) {
		t.Errorf("targets = %q, want %q", offered, want)
	}
	if got := mustPermanentNamed(t, g, 0, "Syndicate Liquidators").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Syndicate Liquidators has %d +1/+1 counters, want 2", got)
	}
	if got := mustPermanentNamed(t, g, 1, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Grizzly Bears has %d +1/+1 counters, want 0", got)
	}
}
