package cards

import "mtg-engine/model"

func biomassMutation() *model.OracleCard {
	return model.Instant(face("Biomass Mutation", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := model.Fixed(model.PT{Power: ctx.X(), Toughness: ctx.X()})
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ctx.Permanents(creatureYouControl())), Mods: []model.Mod{model.SetPT{PT: x}}})
			})},
		},
	}))
}
