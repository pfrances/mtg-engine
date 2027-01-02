package cards

import "mtg-engine/model"

func extractPower() *model.OracleCard {
	return model.Sorcery(face("Extract Power", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				those := lookAndExileTopFaceDown(ctx, ctx.Players()...)
				ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: playWithoutPayingFromExile(those)})
			})},
		},
	}))
}
