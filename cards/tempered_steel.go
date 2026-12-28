package cards

import "mtg-engine/model"

func temperedSteel() *model.OracleCard {
	return model.Permanent(face("Tempered Steel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
		},
	}))
}
