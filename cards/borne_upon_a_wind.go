package cards

import "mtg-engine/model"

func borneUponAWind() *model.OracleCard {
	return model.Instant(face("Borne Upon a Wind", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: model.AnySpell}}}})
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}
