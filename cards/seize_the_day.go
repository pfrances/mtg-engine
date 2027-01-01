package cards

import "mtg-engine/model"

func seizeTheDay() *model.OracleCard {
	return model.Sorcery(face("Seize the Day", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(2, model.ColorRed)})}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Untap(targets...)
				if ctx.Step().IsMain() { // there is no "this main phase" to be after in another phase
					ctx.AddPhases(model.PhaseCombat, model.PhasePostcombatMain)
				}
			})},
		},
	}))
}
