// Package testcards holds the fixture cards of the engine's tests: real printed cards, written for the tests and changed with them alone,
// so that a change to a card of package cards leaves a test of a rule as it was (docs/testing.md).
package testcards

import "mtg-engine/model"

// All returns every fixture card, built anew by each call.
func All() []*model.OracleCard {
	return []*model.OracleCard{
		basicLand("Plains", model.Mana{model.ColorWhite: 1}, "({T}: Add {W}.)"),
		basicLand("Island", model.Mana{model.ColorBlue: 1}, "({T}: Add {U}.)"),
		basicLand("Swamp", model.Mana{model.ColorBlack: 1}, "({T}: Add {B}.)"),
		basicLand("Mountain", model.Mana{model.ColorRed: 1}, "({T}: Add {R}.)"),
		basicLand("Forest", model.Mana{model.ColorGreen: 1}, "({T}: Add {G}.)"),
		vanillaCreature("Grizzly Bears", "Bear", model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}}, 2, 2),
		vanillaCreature("Hill Giant", "Giant", model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}}, 3, 3),
		embraceOblivion(),
		supernaturalStamina(),
	}
}

// basicLand returns the basic land of the name, which has the land type of its name (305.6) and so the intrinsic ability "{T}: Add [its mana symbol]".
func basicLand(name string, mana model.Mana, oracle string) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       name,
		Supertypes: model.NewSupertypeSet(model.SupertypeBasic),
		Types:      model.NewTypeSet(model.CardTypeLand),
		Subtypes:   model.ListOf(name),
		Oracle:     oracle,
		Abilities:  []model.Ability{model.AddsMana(mana)},
	})
}

// vanillaCreature returns the creature card of the name that has no ability.
func vanillaCreature(name, subtype string, cost model.ManaCost, power, toughness int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      name,
		ManaCost:  cost,
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf(subtype),
		Power:     power,
		Toughness: toughness,
	})
}

func embraceOblivion() *model.OracleCard {
	sacrifice := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}
	creatureOrSpacecraft := model.ObjectFilter{Where: func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has("Spacecraft")
	}}
	return model.Sorcery(model.CopiableValues{
		Name:           "Embrace Oblivion",
		ManaCost:       model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:          model.NewTypeSet(model.CardTypeSorcery),
		Oracle:         "As an additional cost to cast this spell, sacrifice an artifact or creature.\nDestroy target creature or Spacecraft.",
		AdditionalCost: model.Cost{Sacrifice: &sacrifice},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrSpacecraft), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})},
		},
	})
}

func supernaturalStamina() *model.OracleCard {
	returns := model.WheneverThat(model.Dies(model.This()), model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
		if left, ok := died.First(); ok {
			ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}, Tapped: true}, left.Became)
		}
	}))
	return model.Instant(model.CopiableValues{
		Name:     "Supernatural Stamina",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Until end of turn, target creature gets +2/+0 and gains \"When this creature dies, return it to the battlefield tapped under its owner's control.\"",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.ModifyPT{PT: model.PT{Power: 2}}, model.GrantAbility{Ability: returns},
				}})
			})},
		},
	})
}
