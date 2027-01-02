package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The abilities of Hulkbuster Armor, after the static ability printed before them.
const (
	hulkbusterEquipHero = 1
	hulkbusterEquip     = 2
)

// TestHulkbusterArmorEquipHeroMakesAHeroANineNineFlier checks "Equip Hero {3}" and "Equipped creature has base power and toughness 9/9 and has flying".
func TestHulkbusterArmorEquipHeroMakesAHeroANineNineFlier(t *testing.T) {
	t.Parallel()

	theirs := engine.Permanent{Card: "Human Torch", Owner: 1, EnteredUnder: 1}
	g := mustGameAt(t, mainPhase(nil, append(with(lands("Forest", 3), "Hulkbuster Armor", "Human Torch", "Grizzly Bears"), theirs)...))
	armor := mustPermanentNamed(t, g, 0, "Hulkbuster Armor").ID
	for name, id := range map[string]model.ObjectID{
		"Grizzly Bears": mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, "the opponent's Human Torch": mustPermanentNamed(t, g, 1, "Human Torch").ID,
	} {
		err := g.ActivateAbility(0, armor, hulkbusterEquipHero, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(id)}}})
		if !errors.Is(err, engine.ErrIllegalTarget) {
			t.Errorf("ActivateAbility(0, equip Hero, %s) error = %v, want %v", name, err, engine.ErrIllegalTarget)
		}
	}

	mustActivateAndResolve(t, g, "Hulkbuster Armor", hulkbusterEquipHero, model.TargetObject(mustPermanentNamed(t, g, 0, "Human Torch").ID))

	o := mustPermanentNamed(t, g, 0, "Human Torch")
	if o.Power != 9 || o.Toughness != 9 || !o.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Human Torch equipped is %d/%d, flying %t, want 9/9 flying", o.Power, o.Toughness, o.Keywords.Has(model.KeywordFlying))
	}
}

// TestHulkbusterArmorEquipCostsSixForAnotherCreature checks "Equip {6}".
func TestHulkbusterArmorEquipCostsSixForAnotherCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(lands("Forest", 6), "Hulkbuster Armor", "Grizzly Bears")...))

	mustActivateAndResolve(t, g, "Hulkbuster Armor", hulkbusterEquip, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{9, 9} {
		t.Errorf("Grizzly Bears equipped is %v, want [9 9]", got)
	}
}
