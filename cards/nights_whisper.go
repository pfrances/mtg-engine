package cards

import "mtg-engine/model"

func nightsWhisper() *model.OracleCard {
	return model.Sorcery(face("Night's Whisper", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.LoseLife(2, ctx.You())
			})},
		},
	}))
}
