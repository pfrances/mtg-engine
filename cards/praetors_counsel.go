package cards

import "mtg-engine/model"

func praetorsCounsel() *model.OracleCard {
	return model.Sorcery(face("Praetor's Counsel", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.ReturnToHand(ctx.Graveyard(ctx.You(), model.ObjectFilter{})...)
				ctx.Exile(ctx.Source())
				ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}})
			})},
		},
	}))
}
