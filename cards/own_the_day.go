package cards

import "mtg-engine/model"

func ownTheDay() *model.OracleCard {
	return model.Sorcery(face("Own the Day", model.CopiableValues{
		Cast: func(v model.View, _ model.AnnouncedCasting, cost model.Cost) model.Cost {
			return cost.Less(model.Generic(opponentsAttacked(v)))
		},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				var attacked []model.ObjectID
				for _, id := range ctx.Permanents(creature()) {
					if ctx.AttackedThisTurn(id) {
						attacked = append(attacked, id)
					}
				}
				ctx.Untap(attacked...)
				ctx.AddPhases(model.PhaseCombat, model.PhasePostcombatMain)
			})},
		},
	}))
}
