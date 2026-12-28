package cards

import "mtg-engine/model"

func combatCelebrant() *model.OracleCard {
	return model.Permanent(face("Combat Celebrant", model.CopiableValues{
		Abilities: model.ExertAsItAttacks(true, 1, model.Do(func(ctx model.Ctx) {
			ctx.Untap(ctx.Permanents(another(youControl(creature())))...)
			ctx.AddPhases(model.PhaseCombat)
		})),
	}))
}
