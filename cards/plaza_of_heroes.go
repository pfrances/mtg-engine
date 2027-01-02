package cards

import "mtg-engine/model"

func plazaOfHeroes() *model.OracleCard {
	legendary := model.ObjectFilter{Supertypes: model.NewSupertypeSet(model.SupertypeLegendary)}
	legendaryCreature := legendary
	legendaryCreature.Types = model.NewTypeSet(model.CardTypeCreature)
	forLegendarySpells := func(_ model.View, use model.ManaUse) bool {
		return use.Spell != nil && use.Spell.Supertypes.Has(model.SupertypeLegendary)
	}
	yourLegendary := youControl(legendary)
	return model.Permanent(face("Plaza of Heroes", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Only: forLegendarySpells}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindColorAmong, Among: &yourLegendary},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(3), Tap: true, ExileSelf: true},
				Effect: model.On(model.TargetPermanent(legendaryCreature), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
						model.AddKeywords{Keywords: keywords(model.KeywordHexproof, model.KeywordIndestructible)},
					}})
				}),
			},
		},
	}))
}
