package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestColossalCloneMasterCopiesALegendaryCreatureAsNonlegendaryOfTheLandsSize checks "You may have this creature enter as a copy of any creature on the
// battlefield, except it isn't legendary and it has "This creature's power and toughness are each equal to the number of differently named lands you
// control."": the legend rule keeps both, and the copy is 2/2 with two differently named lands among six, not 5/5 as printed on the card copied.
func TestColossalCloneMasterCopiesALegendaryCreatureAsNonlegendaryOfTheLandsSize(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, copying{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Colossal Clone Master"}}, {Life: 20}},
		Battlefield: permanentsNamed("Chief Montgomery Scott", "Island", "Island", "Island", "Forest", "Forest", "Forest"),
	})
	mustCastFromHandAndResolve(t, g)

	var copies []engine.Object
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name == "Chief Montgomery Scott" {
			copies = append(copies, o)
		}
	}
	if len(copies) != 2 {
		t.Fatalf("Permanents(0) hold %d Chief Montgomery Scotts, want 2", len(copies))
	}
	clone := copies[1]
	if clone.Supertypes.Has(model.SupertypeLegendary) || clone.Power != 2 || clone.Toughness != 2 {
		t.Errorf("the copy is legendary %t, %d/%d, want not legendary, 2/2", clone.Supertypes.Has(model.SupertypeLegendary), clone.Power, clone.Toughness)
	}
	if original := copies[0]; !original.Supertypes.Has(model.SupertypeLegendary) || original.Power != 3 {
		t.Errorf("the original is legendary %t, power %d, want legendary, 3", original.Supertypes.Has(model.SupertypeLegendary), original.Power)
	}
}

// TestColossalCloneMasterKeepsTheAbilitiesOfTheCreatureCopied checks that "it has "This creature's power and toughness ..."" adds to what the copy takes:
// a copy of Wall of Omens still draws a card as it enters, at the size of two differently named lands.
func TestColossalCloneMasterKeepsTheAbilitiesOfTheCreatureCopied(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, copying{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Colossal Clone Master"}, Library: engine.NewLibrary("Mountain")}, {Life: 20}},
		Battlefield: permanentsNamed("Wall of Omens", "Island", "Island", "Island", "Forest", "Forest", "Forest"),
	})
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	permanents := g.Permanents(0)
	clone, ok := g.Object(permanents[len(permanents)-1])
	if drawn := names(g, g.Hand(0)); !ok || clone.Name != "Wall of Omens" || clone.Power != 2 || !slices.Equal(drawn, []string{"Mountain"}) {
		t.Errorf("the copy is %q of power %d and its controller drew %v, want a Wall of Omens of power 2 and a Mountain", clone.Name, clone.Power, drawn)
	}
}

// copying chooses to copy the first permanent offered, and as [engine.DefaultChooser] does otherwise.
type copying struct{ engine.DefaultChooser }

func (c copying) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action != model.ActionCopy {
		return c.DefaultChooser.Choose(v, choice)
	}
	return []int{0}, true
}
