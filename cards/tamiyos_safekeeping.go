package cards

import "mtg-engine/model"

func tamiyosSafekeeping() *model.OracleCard {
	return model.Instant(face("Tamiyo's Safekeeping", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(youControl(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.AddKeywords{Keywords: keywords(model.KeywordHexproof, model.KeywordIndestructible)},
				}})
				ctx.GainLife(2, ctx.You())
			})},
		},
	}))
}
