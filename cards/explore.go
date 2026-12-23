package cards

import "mtg-engine/model"

func explore() *model.OracleCard {
	return model.Sorcery(face("Explore", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AdditionalLandPlays{Players: model.You(), N: 1}}}})
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}
