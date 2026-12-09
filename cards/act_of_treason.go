package cards

import "mtg-engine/model"

func actOfTreason() *model.OracleCard {
	return model.Sorcery(face("Act of Treason", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
				ctx.Untap(targets...)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}})
			})},
		},
	}))
}
