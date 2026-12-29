package cards

import "mtg-engine/model"

func chronomanticEscape() *model.OracleCard {
	return model.Sorcery(face("Chronomantic Escape", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: creature()}, Mod: model.CantAttackYou{OnlyPlayer: true}}}})
				if exiled := ctx.Exile(ctx.Source()); len(exiled) > 0 {
					ctx.PutCounters(model.CounterKindTime, 3, exiled[0].Became)
				}
			})},
		}, model.Suspend(3, cost(2, model.ColorWhite), 2)...),
	}))
}
