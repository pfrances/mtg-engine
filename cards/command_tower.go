package cards

import "mtg-engine/model"

func commandTower() *model.OracleCard {
	return model.Permanent(face("Command Tower", model.CopiableValues{
		Abilities: []model.Ability{addsCommanderIdentityColor()},
	}))
}
