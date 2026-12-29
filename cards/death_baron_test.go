package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestDeathBaronGivesSkeletonsAndOtherZombiesPlusOneAndDeathtouch checks "Skeletons you control and other Zombies you control get +1/+1 and have deathtouch.".
func TestDeathBaronGivesSkeletonsAndOtherZombiesPlusOneAndDeathtouch(t *testing.T) {
	t.Parallel()

	// No card of the catalog is a Skeleton.
	skeletons := model.Permanent(model.CopiableValues{
		Name: "Drudge Skeletons", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Skeleton"),
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}}, Power: 1, Toughness: 1,
	})
	g := mustGameWith(t, mainPhase(nil, with(theirs("Severed Legion", "Drudge Skeletons"), "Death Baron", "Khenra Eternal", "Drudge Skeletons", "Grizzly Bears")...), skeletons)

	for _, tc := range []struct {
		player     model.PlayerID
		name       string
		pt         [2]int
		deathtouch bool
	}{
		{0, "Drudge Skeletons", [2]int{2, 2}, true},
		{0, "Khenra Eternal", [2]int{3, 3}, true},
		{0, "Death Baron", [2]int{2, 2}, false},
		{0, "Grizzly Bears", [2]int{2, 2}, false},
		{1, "Severed Legion", [2]int{2, 2}, false},
		{1, "Drudge Skeletons", [2]int{1, 1}, false},
	} {
		o := mustPermanentNamed(t, g, tc.player, tc.name)
		if got := [2]int{o.Power, o.Toughness}; got != tc.pt {
			t.Errorf("player %d's %s is %v, want %v", tc.player, tc.name, got, tc.pt)
		}
		if got := o.Keywords.Has(model.KeywordDeathtouch); got != tc.deathtouch {
			t.Errorf("player %d's %s has deathtouch: %t, want %t", tc.player, tc.name, got, tc.deathtouch)
		}
	}
}

// TestDeathBaronThatIsASkeletonGivesItselfPlusOneAndDeathtouch checks "Skeletons you control", which "other" does not qualify.
func TestDeathBaronThatIsASkeletonGivesItselfPlusOneAndDeathtouch(t *testing.T) {
	t.Parallel()

	// No card of the catalog makes a creature a Skeleton.
	ossifier := model.Permanent(model.CopiableValues{
		Name: "Probe Ossifier", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mods:    []model.Mod{model.AddSubtypes{Subtypes: model.ListOf("Skeleton")}},
		}}},
	})
	g := mustGameWith(t, mainPhase(nil, permanentsNamed("Probe Ossifier", "Death Baron")...), ossifier)

	baron := mustPermanentNamed(t, g, 0, "Death Baron")
	if got := [2]int{baron.Power, baron.Toughness}; got != [2]int{3, 3} || !baron.Keywords.Has(model.KeywordDeathtouch) {
		t.Errorf("Death Baron is %v with keywords %v, want [3 3] with deathtouch", got, baron.Keywords)
	}
}
