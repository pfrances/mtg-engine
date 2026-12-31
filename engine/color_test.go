package engine_test

// Turn to Frog, {1}{U}: "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1." Hill Giant is red.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule105_3_ANewColorReplacesThePreviousOnesUntilTheEffectEnds checks that a creature that "becomes a blue" one is blue alone (613.1e), its mana cost what it was,
// and its printed color again once the effect has ended.
func TestRule105_3_ANewColorReplacesThePreviousOnesUntilTheEffectEnds(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Turn to Frog"}, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1}},
	})
	giant := g.Permanents(1)[0]
	printed := mustObject(t, g, giant).ManaCost

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(giant)}}})
	mustResolveStack(t, g)

	frog := mustObject(t, g, giant)
	if want := model.NewColors(model.ColorBlue); frog.Colors != want || frog.ManaCost != printed {
		t.Errorf("Hill Giant turned to a frog has colors %v and mana cost %v, want %v and %v", frog.Colors, frog.ManaCost, want, printed)
	}

	mustPassUntil(t, g, 4, model.StepUpkeep)

	if got, want := mustObject(t, g, giant).Colors, model.NewColors(model.ColorRed); got != want {
		t.Errorf("Hill Giant's colors once the turn has ended = %v, want %v", got, want)
	}
}

// TestRule604_3_AColorDefiningAbilityFunctionsInEveryZone checks 604.3, 105.2: Transguild Courier, a {4} creature that "is all colors", is all five wherever it is, the stack included.
func TestRule604_3_AColorDefiningAbilityFunctionsInEveryZone(t *testing.T) {
	t.Parallel()

	const courier = "Transguild Courier"
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{courier, courier}, Library: engine.NewLibrary(courier), Graveyard: []string{courier}, Exile: []string{courier}},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: courier}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	})
	cast := g.Hand(0)[1]
	if err := g.CastSpell(0, cast, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}

	zones := map[string]model.ObjectID{
		"library": g.Library(0)[0], "hand": g.Hand(0)[0], "graveyard": g.Graveyard(0)[0], "exile": g.Exile()[0],
		"battlefield": g.Permanents(0)[0], "stack": g.Stack()[0],
	}
	want := model.NewColors(model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen)
	for zone, id := range zones {
		if got := mustObject(t, g, id).Colors; got != want {
			t.Errorf("Transguild Courier's colors in the %s = %b, want %b", zone, got, want)
		}
	}
}

// TestRule613_3_AColorDefiningAbilityAppliesBeforeTheOtherEffectsOfLayer5 checks 613.3, 613.1e: Darkest Hour, "All creatures are black.", was on the battlefield before
// Transguild Courier entered it, and its effect still applies after the Courier's "is all colors", so the Courier is black alone.
func TestRule613_3_AColorDefiningAbilityAppliesBeforeTheOtherEffectsOfLayer5(t *testing.T) {
	t.Parallel()

	black := model.NewColors(model.ColorBlack)
	darkestHour := model.Permanent(model.CopiableValues{
		Name:     "Darkest Hour",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "All creatures are black.",
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mods:    []model.Mod{model.SetColors{Colors: black}},
		}}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, darkestHour)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Darkest Hour"}, {Card: "Transguild Courier"}},
	})

	if got := mustObject(t, g, g.Permanents(0)[1]).Colors; got != black {
		t.Errorf("Transguild Courier's colors under Darkest Hour = %b, want %b", got, black)
	}
}
