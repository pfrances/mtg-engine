package cards

import "mtg-engine/model"

func carefulStudy() *model.OracleCard {
	return model.Sorcery(face("Careful Study", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(2, ctx.You())
			ctx.Discard(model.Discarding{N: 2}, ctx.You())
		})}},
	}))
}
