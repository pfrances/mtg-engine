package cards_test

import "testing"

func TestCoOptionAdjutantDrawsForEachArtifactCreatureThatDealsCombatDamageToAPlayer(t *testing.T) {
	t.Parallel()

	g := mustHitWith(t, nil, "Co-Option Adjutant", "Command Subadjunct", "Grizzly Bears")

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("Hand(0) has %d cards, want 2: one for each of the two artifact creatures", got)
	}
}
