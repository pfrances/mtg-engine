package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// flyers is a filter for the creatures with flying.
var flyers = model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Keywords: model.NewKeywordSet(engine.KeywordFlying)} //nolint:gochecknoglobals // a read-only fixture

// TestRule611_3a_StaticEffectAffectsWhatItsTextIndicatesBeforeItApplies checks that a static ability's effect affects the objects its text indicates
// as the layers have made them before it applies, all of them, even though applying it to some changes what its text would indicate (611.3a).
func TestRule611_3a_StaticEffectAffectsWhatItsTextIndicatesBeforeItApplies(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angels := []engine.ObjectID{engine.PutOntoBattlefield(g, 0, "Serra Angel"), engine.PutOntoBattlefield(g, 1, "Serra Angel")}
	engine.PutCardOntoBattlefield(g, 1, model.Permanent(model.CopiableValues{
		Name: "Test Grounding", Types: model.NewTypeSet(model.CardTypeEnchantment),
		// "As long as two or more creatures have flying, creatures with flying lose all abilities."
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: flyers.Types, Keywords: flyers.Keywords,
					Where: func(v model.View, _ model.Object) bool { return len(v.Permanents(flyers)) >= 2 },
				}},
				Mods: []model.Mod{model.LoseAll{}},
			}},
		},
	}))
	for _, id := range angels {
		wantKeyword(t, g, id, engine.KeywordFlying, false, "a Serra Angel")
	}
}

// TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn checks that a static ability's effect in layer 6 reads the objects as the layers have made them so far:
// a resolution's effect with an earlier timestamp has applied (611.3a, 613.7a), and one with a later timestamp has too when applying it would change what
// the static ability's effect applies to, which makes the static ability's effect depend on it (613.8a).
func TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn(t *testing.T) {
	t.Parallel()

	// "Creature cards in your hand have flash as long as you control a creature with flying."
	academy := model.Permanent(model.CopiableValues{
		Name: "Test Academy", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneHand), Filter: model.ObjectFilter{Where: func(v model.View, o model.Object) bool {
					return o.Owner == v.You() && len(v.Permanents(model.ObjectFilter{
						Types: flyers.Types, Keywords: flyers.Keywords, Controller: model.ControllerYou,
					})) > 0
				}}},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlash)}},
			}},
		},
	})

	t.Run("flying_given_before_the_source_entered", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying))
		engine.PutCardOntoBattlefield(g, 0, academy)
		inHand := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, inHand, model.KeywordFlash, true, "a card in hand")
	})

	t.Run("flying_given_after_the_source_entered", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.PutCardOntoBattlefield(g, 0, academy)
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying))
		inHand := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, inHand, model.KeywordFlash, true, "a card in hand")
	})

	t.Run("flyer_under_dress_down", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Serra Angel")
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		engine.PutCardOntoBattlefield(g, 0, academy)
		inHand := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, inHand, model.KeywordFlash, false, "a card in hand")
	})
}

// TestRule613_8a_GrantWaitsForTheRemovalOfItsSourcesAbilities checks that Teferi, Mage of Zhalfir's grant depends on Dress Down's removal of abilities,
// so applies after it whatever their timestamps, and so doesn't exist (604.2, 613.8a).
func TestRule613_8a_GrantWaitsForTheRemovalOfItsSourcesAbilities(t *testing.T) {
	t.Parallel()

	// Each enters in turn, under its controller: Teferi under player 0, Dress Down under player 1.
	controllers := map[string]engine.PlayerID{"Teferi, Mage of Zhalfir": 0, "Dress Down": 1}
	for name, order := range map[string][]string{
		"dress_down_first": {"Dress Down", "Teferi, Mage of Zhalfir"},
		"teferi_first":     {"Teferi, Mage of Zhalfir", "Dress Down"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			ids := map[string]engine.ObjectID{}
			for _, card := range order {
				ids[card] = engine.PutOntoBattlefield(g, controllers[card], card)
			}
			teferi := ids["Teferi, Mage of Zhalfir"]
			bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
			wantKeyword(t, g, bears, model.KeywordFlash, false, "a creature card in hand")
			wantKeyword(t, g, teferi, model.KeywordFlash, false, "Teferi itself")
		})
	}
}

// TestRule613_1f_OneAbilityRemovesAbilitiesAndSetsPowerAndToughnessAndGoesWhole checks Sludge Monster's static ability, which has the creatures with slime counters lose all abilities (613.1f) and
// have base power and toughness 2/2 (613.4b): both at once for a Serra Angel with a slime counter, and once Sludge Monster loses its abilities to Dress Down, neither (604.2, 613.8a),
// whichever of them is older.
func TestRule613_1f_OneAbilityRemovesAbilitiesAndSetsPowerAndToughnessAndGoesWhole(t *testing.T) {
	t.Parallel()

	t.Run("alone", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
		engine.PutOntoBattlefield(g, 1, "Sludge Monster")
		wantKeyword(t, g, angel, engine.KeywordFlying, true, "Serra Angel without a slime counter")
		wantPower(t, g, angel, 4, 4, "Serra Angel without a slime counter")
		engine.PutCounters(g, angel, engine.CounterKindSlime, 1)
		wantKeyword(t, g, angel, engine.KeywordFlying, false, "Serra Angel with a slime counter")
		wantPower(t, g, angel, 2, 2, "Serra Angel with a slime counter")
	})

	for name, dressDownFirst := range map[string]bool{"dress_down_first": true, "dress_down_last": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
			engine.PutCounters(g, angel, engine.CounterKindSlime, 1)
			if dressDownFirst {
				engine.PutOntoBattlefield(g, 0, "Dress Down")
			}
			engine.PutOntoBattlefield(g, 1, "Sludge Monster")
			if !dressDownFirst {
				engine.PutOntoBattlefield(g, 0, "Dress Down")
			}
			wantKeyword(t, g, angel, engine.KeywordFlying, false, "Serra Angel")
			wantPower(t, g, angel, 4, 4, "Serra Angel, which Sludge Monster no longer sets")
		})
	}
}

// TestRule122_6_SludgeMonsterPutsASlimeCounterOnTheCreatureItTargets checks 122.6, 613.1f: Sludge Monster's ability, which triggers as it enters, puts a slime counter
// on Serra Angel, which then loses flying and is 2/2.
func TestRule122_6_SludgeMonsterPutsASlimeCounterOnTheCreatureItTargets(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")
	mustCastWith(t, g, 0, "Sludge Monster", engine.CastChoices{},
		engine.ColorBlue, engine.ColorBlue, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
	passAll(g) // Sludge Monster resolves, and its ability triggers
	passAll(g) // the ability resolves

	if got := g.Counters(angel, engine.CounterKindSlime); got != 1 {
		t.Fatalf("Counters(Serra Angel, slime) = %d, want 1", got)
	}
	wantKeyword(t, g, angel, engine.KeywordFlying, false, "Serra Angel with a slime counter")
	wantPower(t, g, angel, 2, 2, "Serra Angel with a slime counter")
}

// citanulHierophantsCard is Citanul Hierophants.
func citanulHierophantsCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Citanul Hierophants", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 1}},
		Oracle: "Creatures you control have \"{T}: Add {G}.\"",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Druid"), Power: 3, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.AddsMana(model.Mana{model.ColorGreen: 1})}},
			}},
		},
	})
}

// cryptolithRiteCard is Cryptolith Rite.
func cryptolithRiteCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Cryptolith Rite", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Oracle: "Creatures you control have \"{T}: Add one mana of any color.\"",
		Types:  model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor}}},
			}},
		},
	})
}

// piaNalaarCard is Pia Nalaar, a creature with three abilities, so that the slice of its abilities has room to spare.
//
// Left out: the effects of all three abilities.
func piaNalaarCard() *model.OracleCard {
	nothing := model.Do(func(model.Ctx) {})
	artifact := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}
	return model.Permanent(model.CopiableValues{
		Name: "Pia Nalaar", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Oracle: "When Pia Nalaar enters, create a 1/1 colorless Thopter artifact creature token with flying.\n" +
			"{1}{R}: Target artifact creature gets +1/+0 until end of turn.\n" +
			"{1}, Sacrifice an artifact: Target creature can't block this turn.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Artificer"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}}}, Effect: nothing},
			model.ActivatedAbility{Cost: model.Cost{Mana: model.Generic(1), SacrificeN: model.SacrificeCost{N: 1, Filter: &artifact}}, Effect: nothing},
			model.Whenever(model.Enters(model.This()), nothing).Paragraph(1),
		},
	})
}

// TestRule613_1f_TwoPermanentsOfTheSameCardEachHaveTheManaAbilityTheirOwnEffectGave checks 613.1f, 605.1a: player 0's Pia Nalaar has "{T}: Add {G}" from their Citanul Hierophants and
// player 1's "{T}: Add one mana of any color" from their Cryptolith Rite, each in addition to its three abilities; tapping each for the fourth adds the mana its own effect gave,
// and player 2's, which was given none, has no fourth.
func TestRule613_1f_TwoPermanentsOfTheSameCardEachHaveTheManaAbilityTheirOwnEffectGave(t *testing.T) {
	t.Parallel()

	const given = 3 // the index of the ability an effect adds after the three the card has
	g := newPlayerGame(t, 0, nil, piaNalaarCard(), citanulHierophantsCard(), cryptolithRiteCard())
	engine.PutOntoBattlefield(g, 0, "Citanul Hierophants")
	engine.PutOntoBattlefield(g, 1, "Cryptolith Rite")
	first, second, third := engine.PutOntoBattlefield(g, 0, "Pia Nalaar"), engine.PutOntoBattlefield(g, 1, "Pia Nalaar"), engine.PutOntoBattlefield(g, 2, "Pia Nalaar")

	if err := g.TapForMana(0, first, engine.ManaChoice{Ability: given}); err != nil {
		t.Fatalf("TapForMana(0, the first Pia Nalaar, the ability {G} it was given) returned unexpected error: %v", err)
	}
	if got, other := g.ManaInPool(0, engine.ColorGreen), g.ManaInPool(0, engine.ColorRed); got != 1 || other != 0 {
		t.Errorf("green, red mana in player 0's pool after tapping the first Pia Nalaar = %d, %d, want 1, 0", got, other)
	}
	g.PassPriority() // player 0 passes priority to player 1
	if err := g.TapForMana(1, second, engine.ManaChoice{Ability: given, Color: engine.ColorRed}); err != nil {
		t.Fatalf("TapForMana(1, the second Pia Nalaar, the ability of any color it was given) returned unexpected error: %v", err)
	}
	if got, other := g.ManaInPool(1, engine.ColorRed), g.ManaInPool(1, engine.ColorGreen); got != 1 || other != 0 {
		t.Errorf("red, green mana in player 1's pool after tapping the second Pia Nalaar = %d, %d, want 1, 0", got, other)
	}
	if got := g.ManaInPool(0, engine.ColorGreen); got != 1 {
		t.Errorf("green mana in player 0's pool after tapping the second Pia Nalaar too = %d, want 1", got)
	}
	g.PassPriority() // player 1 passes priority to player 2
	if err := g.TapForMana(2, third, engine.ManaChoice{Ability: given}); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("TapForMana(2, the third Pia Nalaar, a fourth ability) error = %v, want %v: nothing gave it one", err, engine.ErrNoManaAbility)
	}
}
