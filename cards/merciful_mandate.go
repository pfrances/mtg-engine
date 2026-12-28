package cards

import "mtg-engine/model"

func mercifulMandate() *model.OracleCard {
	return model.Instant(face("Merciful Mandate", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Untap(ctx.Permanents(youControl(creature()))...)
				if ctx.Step().Phase() == model.PhaseCombat && ctx.May(ctx.You(), model.Purpose{}) {
					ctx.EndCombatPhase()
				}
			})},
		},
	}))
}
