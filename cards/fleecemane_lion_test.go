package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestFleecemaneLionMonstrosityGivesACounterHexproofAndIndestructibleOnce checks "{3}{G}{W}: Monstrosity 1." and "As long as this creature is monstrous, it has
// hexproof and indestructible.": activated again, monstrosity does nothing.
func TestFleecemaneLionMonstrosityGivesACounterHexproofAndIndestructibleOnce(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(append(lands("Forest", 5), lands("Plains", 5)...), "Fleecemane Lion")...))
	if lion := mustPermanentNamed(t, g, 0, "Fleecemane Lion"); lion.Keywords.Has(model.KeywordHexproof) || lion.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Fleecemane Lion that isn't monstrous has hexproof or indestructible")
	}

	for range 2 {
		mustActivateAndResolve(t, g, "Fleecemane Lion", 0)

		lion := mustPermanentNamed(t, g, 0, "Fleecemane Lion")
		if got := lion.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
			t.Errorf("Fleecemane Lion +1/+1 counters = %d, want 1", got)
		}
		if lion.Power != 4 || !lion.Keywords.Has(model.KeywordHexproof) || !lion.Keywords.Has(model.KeywordIndestructible) {
			t.Errorf("monstrous Fleecemane Lion: power %d, hexproof %t, indestructible %t, want 4, true, true",
				lion.Power, lion.Keywords.Has(model.KeywordHexproof), lion.Keywords.Has(model.KeywordIndestructible))
		}
	}
}
