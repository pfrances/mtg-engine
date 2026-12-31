package cards

import "mtg-engine/model"

func syphonMind() *model.OracleCard {
	return model.Sorcery(face("Syphon Mind", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				discarded := ctx.Discard(model.Discarding{N: 1}, ctx.Opponents()...)
				ctx.Draw(len(discarded), ctx.You())
			})},
		},
	}))
}
