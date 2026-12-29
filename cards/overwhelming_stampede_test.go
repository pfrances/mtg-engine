package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestOverwhelmingStampedeGivesYourCreaturesTheGreatestPower checks "creatures you control gain trample and get +X/+X, where X is the greatest power among creatures you control.".
func TestOverwhelmingStampedeGivesYourCreaturesTheGreatestPower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Overwhelming Stampede"}, with(append(forests(5), opponents("Gigantosaurus")...), "Hill Giant", "Grizzly Bears")...))

	mustCastFromHandAndResolve(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{5, 5} {
		t.Errorf("Grizzly Bears = %v, want 5/5", got)
	}
	if !mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordTrample) {
		t.Error("Grizzly Bears has no trample")
	}
	theirs := mustPermanentNamed(t, g, 1, "Gigantosaurus")
	if theirs.Power != 10 || theirs.Keywords.Has(model.KeywordTrample) {
		t.Errorf("an opponent's Gigantosaurus = %d power, trample %v, want 10 and none", theirs.Power, theirs.Keywords.Has(model.KeywordTrample))
	}
}
