package cards_test

import "testing"

// TestDragonlordsServantMakesItsControllersDragonSpellsCostOneLess checks "Dragon spells you cast cost {1} less to cast.".
func TestDragonlordsServantMakesItsControllersDragonSpellsCostOneLess(t *testing.T) {
	t.Parallel()

	got := []int{
		genericCostWith(t, "Shimmer Dragon", permanentsNamed("Dragonlord's Servant")...),
		genericCostWith(t, "Hill Giant", permanentsNamed("Dragonlord's Servant")...),
		genericCostWith(t, "Shimmer Dragon", opponents("Dragonlord's Servant")...),
	}

	if got[0] != 3 || got[1] != 3 || got[2] != 4 {
		t.Errorf("generic of a Dragon, another creature, and a Dragon with an opponent's Servant = %v, want [3 3 4]", got)
	}
}
