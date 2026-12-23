package cards

import "mtg-engine/model"

func azusaLostButSeeking() *model.OracleCard {
	return model.Permanent(face("Azusa, Lost but Seeking", model.CopiableValues{
		Abilities: []model.Ability{additionalLandPlays(2)},
	}))
}
