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
	if mustPlayer(t, g, 0).Life != 23 || mustPlayer(t, g, 1).Life != 15 {
		t.Errorf("Player(0).Life, Player(1).Life = %d, %d, want 23, 15: lifelink", mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life)
	}
}
