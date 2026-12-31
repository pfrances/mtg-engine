package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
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

// TestNettlecystEquipsOneOfTwoGerms checks living weapon under Anointed Procession: two Germs are created, the Equipment is attached to the one its
// controller chooses (702.92a), and the other dies, a 0/0.
func TestNettlecystEquipsOneOfTwoGerms(t *testing.T) {
	t.Parallel()

	chooser := &equippingTheFirstGerm{}
	g := mustGameChoosingAt(t, chooser, mainPhase([]string{"Nettlecyst"}, append(lands("Plains", 3), permanentsNamed("Anointed Procession")...)...))

	mustCastAndResolve(t, g, "Nettlecyst")

	if got := countNamed(g, 0, "Phyrexian Germ Token"); got != 1 {
		t.Fatalf("%d Germs on the battlefield, want the equipped one", got)
	}
	if germ := mustPermanentNamed(t, g, 0, "Phyrexian Germ Token"); len(chooser.germs) != 2 || germ.ID != chooser.germs[0] {
		t.Errorf("Germ %d is left, offered %v, want the first of two", germ.ID, chooser.germs)
	}
}

// equippingTheFirstGerm attaches to the first of the objects offered, and keeps them all.
type equippingTheFirstGerm struct {
	engine.DefaultChooser

	germs []model.ObjectID
}

func (c *equippingTheFirstGerm) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionAttach {
		return c.DefaultChooser.Choose(v, choice)
	}
	for _, o := range choice.Options {
		c.germs = append(c.germs, o.Object)
	}
	return []int{0}, true
}
