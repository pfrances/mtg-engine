package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestBladeOfSelvesGivesTheEquippedCreatureMyriad checks "Equipped creature has myriad." and "Equip {4}".
func TestBladeOfSelvesGivesTheEquippedCreatureMyriad(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Blade of Selves", "Grizzly Bears", "Hill Giant", "Forest", "Forest", "Forest", "Forest")...))

	mustActivateAndResolve(t, g, "Blade of Selves", 1, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	for name, want := range map[string]bool{"Grizzly Bears": true, "Hill Giant": false} {
		if got := mustPermanentNamed(t, g, 0, name).Keywords.Has(model.KeywordMyriad); got != want {
			t.Errorf("%s: has myriad = %t, want %t", name, got, want)
		}
	}
	if got := tappedPermanents(g); got != 4 {
		t.Errorf("tapped permanents = %d, want the four Forests of Equip {4}", got)
	}
}
