package cards

import "mtg-engine/model"

func ruinousUltimatum() *model.OracleCard {
	return model.Sorcery(face("Ruinous Ultimatum", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: destroyAll(anOpponentControls(nonland()))},
		},
	}))
}
