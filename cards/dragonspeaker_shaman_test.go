package cards_test

import "testing"

// TestDragonspeakerShamanMakesItsControllersDragonSpellsCostTwoLess checks "Dragon spells you cast cost {2} less to cast.".
func TestDragonspeakerShamanMakesItsControllersDragonSpellsCostTwoLess(t *testing.T) {
	t.Parallel()

	got := []int{
		genericCostWith(t, "Shimmer Dragon", permanentsNamed("Dragonspeaker Shaman")...),
		genericCostWith(t, "Hill Giant", permanentsNamed("Dragonspeaker Shaman")...),
		genericCostWith(t, "Shimmer Dragon", opponents("Dragonspeaker Shaman")...),
	}

	if got[0] != 2 || got[1] != 3 || got[2] != 4 {
		t.Errorf("generic of a Dragon, another creature, and a Dragon with an opponent's Shaman = %v, want [2 3 4]", got)
	}
}
