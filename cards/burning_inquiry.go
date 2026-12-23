package cards

import "mtg-engine/model"

func burningInquiry() *model.OracleCard {
	return model.Sorcery(face("Burning Inquiry", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(3, ctx.Players()...)
			ctx.Discard(model.Discarding{N: 3, AtRandom: true}, ctx.Players()...)
		})}},
	}))
}
