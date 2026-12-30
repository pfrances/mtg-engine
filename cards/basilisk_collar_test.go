package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestBasiliskCollarGivesTheEquippedCreatureDeathtouchAndLifelink checks "Equipped creature has deathtouch and lifelink." and "Equip {2}".
func TestBasiliskCollarGivesTheEquippedCreatureDeathtouchAndLifelink(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Basilisk Collar", "Grizzly Bears", "Hill Giant", "Forest", "Forest")...))

	mustActivateAndResolve(t, g, "Basilisk Collar", 1, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	for _, tc := range []struct {
		name    string
		granted bool
	}{{"Grizzly Bears", true}, {"Hill Giant", false}} {
		k := mustPermanentNamed(t, g, 0, tc.name).Keywords
		if k.Has(model.KeywordDeathtouch) != tc.granted || k.Has(model.KeywordLifelink) != tc.granted {
			t.Errorf("%s: deathtouch, lifelink = %t, %t, want both %t", tc.name, k.Has(model.KeywordDeathtouch), k.Has(model.KeywordLifelink), tc.granted)
		}
	}
	if got := tappedPermanents(g); got != 2 {
		t.Errorf("tapped permanents = %d, want the two Forests of Equip {2}", got)
	}
}
