package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestResearchThiefDrawsForEachArtifactCreatureThatDealsCombatDamage checks "Whenever an artifact creature you control deals combat damage to a player, draw a card.".
func TestResearchThiefDrawsForEachArtifactCreatureThatDealsCombatDamage(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		attackers []string
		want      int
	}{
		{attackers: []string{"Silver Myr", "Silver Myr"}, want: 2},
		{attackers: []string{"Grizzly Bears"}, want: 0},
	} {
		if got := cardsDrawnByAttacking(t, "Research Thief", test.attackers, []model.PlayerID{1, 1}); got != test.want {
			t.Errorf("cards drawn as %q attack = %d, want %d", test.attackers, got, test.want)
		}
	}
}

// TestResearchThiefDrawsNothingForAnOpponentsCreature checks "you control".
func TestResearchThiefDrawsNothingForAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	theirAttackDrawsNothing(t, "Research Thief")
}
