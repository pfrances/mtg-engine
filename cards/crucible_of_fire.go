package cards

import "mtg-engine/model"

func crucibleOfFire() *model.OracleCard {
	yourDragonCreatures := youControl(dragon())
	yourDragonCreatures.Types = creature().Types
	return model.Permanent(face("Crucible of Fire", model.CopiableValues{
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: yourDragonCreatures},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})}},
		}}},
	}))
}
