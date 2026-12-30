package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLightningBoltDealsThreeDamageToAPlayerOrACreature checks "Lightning Bolt deals 3 damage to any target.".
func TestLightningBoltDealsThreeDamageToAPlayerOrACreature(t *testing.T) {
	t.Parallel()

	bears := func(t *testing.T, g *engine.Game) model.Target {
		t.Helper()

		return model.TargetObject(mustPermanentNamed(t, g, 1, "Serra Angel").ID)
	}
	player := func(*testing.T, *engine.Game) model.Target { return model.TargetPlayer(1) }
	tests := []struct {
		name   string
		target func(*testing.T, *engine.Game) model.Target
		life   []int
		damage int
	}{
		{name: "a_player", target: player, life: []int{20, 17}},
		{name: "a_creature", target: bears, life: []int{20, 20}, damage: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, spellStart("Lightning Bolt", []string{"Mountain"}, opponents("Serra Angel")...))

			mustCast(t, g, "Lightning Bolt", tc.target(t, g))
			mustResolveStack(t, g)

			if got := lifeOfEach(g); !slices.Equal(got, tc.life) {
				t.Errorf("life = %v, want %v", got, tc.life)
			}
			if got := mustPermanentNamed(t, g, 1, "Serra Angel").Damage; got != tc.damage {
				t.Errorf("damage on Serra Angel = %d, want %d", got, tc.damage)
			}
		})
	}
}
