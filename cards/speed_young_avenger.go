package cards

import "mtg-engine/model"

func speedYoungAvenger() *model.OracleCard {
	hasty := creature()
	hasty.Keywords = keywords(model.KeywordHaste)
	outrun := model.On(model.TargetPermanent(hasty), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{
			{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{By: model.ObjectFilter{ExcludedKeywords: keywords(model.KeywordHaste)}}},
		}})
	})
	return creatureCard(face("Speed, Young Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(noncreature())), model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if ctx.MayPayMana(ctx.You(), cost(1)) {
						trigger(ctx)
					}
				})
			}, "when you do", outrun)).Paragraph(2),
		},
	}))
}
