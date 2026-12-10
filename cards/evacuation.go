package cards

import "mtg-engine/model"

func evacuation() *model.OracleCard {
	return model.Instant(face("Evacuation", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.ReturnToHand(ctx.Permanents(creature())...) })},
		},
	}))
}
