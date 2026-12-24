package cards

import "mtg-engine/model"

func ruinousUltimatum() *model.OracleCard {
	return model.Sorcery(face("Ruinous Ultimatum", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(anOpponentControls(nonland()))...) })},
		},
	}))
}
