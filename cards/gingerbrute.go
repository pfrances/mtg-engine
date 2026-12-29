package cards

import "mtg-engine/model"

func gingerbrute() *model.OracleCard {
	return model.Permanent(face("Gingerbrute", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.Generic(1)},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
						Scope: model.TheseObjects{ctx.Source()}, Mod: model.CantBeBlocked{By: model.ObjectFilter{ExcludedKeywords: keywords(model.KeywordHaste)}},
					}}})
				}),
			},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: model.Generic(2), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(3, ctx.You()) }),
			},
		},
	}))
}
