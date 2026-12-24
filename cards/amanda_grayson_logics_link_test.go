package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAmandaGraysonCostsOneLessForEachVulcan checks "Affinity for Vulcans (This spell costs {1} less to cast for each Vulcan you control.)": {3}{G} is paid with
// three Forests beside a Vulcan, and not without one, nor beside an opponent's.
func TestAmandaGraysonCostsOneLessForEachVulcan(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		vulcans []engine.Permanent
		cast    bool
	}{
		{name: "no Vulcan", cast: false},
		{name: "a Vulcan", vulcans: []engine.Permanent{{Card: "Commander Spock"}}, cast: true},
		{name: "an opponent's Vulcan", vulcans: []engine.Permanent{{Card: "Commander Spock", Owner: 1, EnteredUnder: 1}}, cast: false},
	} {
		s := searchStart("Amanda Grayson, Logic's Link")
		s.Battlefield = append(s.Battlefield, test.vulcans...)
		g := mustGameAt(t, s)

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != test.cast {
			t.Errorf("%s: CastSpell(0, Amanda Grayson) returned error %v, want a cast spell: %t", test.name, err, test.cast)
		}
	}
}

// TestAmandaGraysonPutsTwoCountersOnACreatureAsALandEnters checks "Landfall — Whenever a land you control enters, put two +1/+1 counters on target creature you control.".
func TestAmandaGraysonPutsTwoCountersOnACreatureAsALandEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, landfallStart("Amanda Grayson, Logic's Link"))

	mustPlayFirstAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Amanda Grayson, Logic's Link").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Amanda Grayson has %d +1/+1 counters, want 2", got)
	}
}
