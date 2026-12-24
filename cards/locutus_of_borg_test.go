package cards_test

import (
	"slices"
	"testing"
)

func TestLocutusOfBorgCreatesABorgForEachArtifactCreatureThatDealsCombatDamageToAPlayer(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Locutus of Borg", "Grizzly Bears")

	if got, want := names(g, g.Permanents(0)), []string{"Locutus of Borg", "Grizzly Bears", "Borg Token"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if g.Life(0) != 23 || g.Life(1) != 15 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 23, 15: lifelink", g.Life(0), g.Life(1))
	}
}
