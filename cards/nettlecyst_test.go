package cards_test

import (
	"testing"
)

// TestNettlecystEntersAttachedToAGerm checks "Living weapon" (702.92a) and "Equipped creature gets +1/+1 for each artifact and/or enchantment you control.": the
// 0/0 Germ is 2/2 with the Equipment and an enchantment, an opponent's artifact not counting.
func TestNettlecystEntersAttachedToAGerm(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Nettlecyst"}, append(append(lands("Plains", 3), permanentsNamed("Glorious Anthem")...), theirs("Sol Ring")...)...))

	mustCastAndResolve(t, g, "Nettlecyst")

	if got := powerToughness(t, g, "Phyrexian Germ Token"); got != [2]int{3, 3} { // 0/0, +2/+2 and the Anthem
		t.Errorf("the Germ is %v, want [3 3]", got)
	}
}

// TestNettlecystIsNotEquippedWithOneMana checks "Equip {2}".
func TestNettlecystIsNotEquippedWithOneMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Nettlecyst", "Grizzly Bears"), lands("Forest", 1)...)...))

	assertCantActivate(t, g, "Nettlecyst", 2, targetingObject(g.Permanents(0)[1]))
}
