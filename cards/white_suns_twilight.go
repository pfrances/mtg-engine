package cards

import "mtg-engine/model"

func whiteSunsTwilight() *model.OracleCard {
	return model.Sorcery(face("White Sun's Twilight", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.GainLife(ctx.X(), ctx.You())
			mites := ctx.CreateTokens(phyrexianMiteToken(), ctx.X())
			if ctx.X() >= 5 {
				destroyAllOtherCreatures(ctx, mites)
			}
		})}},
	}))
}
