package cards

import "mtg-engine/model"

func ancientZiggurat() *model.OracleCard {
	return model.Permanent(face("Ancient Ziggurat", model.CopiableValues{
		Abilities: []model.Ability{addsAnyColorForCreatureSpells()},
	}))
}
