package cards

import "mtg-engine/model"

func aggravatedAssault() *model.OracleCard {
	return model.Permanent(face("Aggravated Assault", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: cost(3, model.ColorRed, model.ColorRed)},
				SorcerySpeed: true,
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Untap(ctx.Permanents(youControl(creature()))...)
					ctx.AddPhases(model.PhaseCombat, model.PhasePostcombatMain)
				}),
			},
		},
	}))
}
