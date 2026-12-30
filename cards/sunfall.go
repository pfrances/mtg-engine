package cards

import "mtg-engine/model"

func sunfall() *model.OracleCard {
	return model.Sorcery(face("Sunfall", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			incubate(ctx, exileAndCount(ctx, ctx.Permanents(creature())))
		})}},
	}))
}
