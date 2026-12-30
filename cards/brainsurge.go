package cards

import "mtg-engine/model"

func brainsurge() *model.OracleCard {
	return model.Instant(face("Brainsurge", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: drawThenPutTwoOnTop(4)}},
	}))
}
