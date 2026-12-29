package cards

import "mtg-engine/model"

func shamanicRevelation() *model.OracleCard {
	return model.Sorcery(face("Shamanic Revelation", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(len(ctx.Permanents(creatureYouControl())), ctx.You())
				ctx.GainLife(4*len(ctx.Permanents(withPowerAtLeast(creatureYouControl(), 4))), ctx.You())
			})},
		},
	}))
}
