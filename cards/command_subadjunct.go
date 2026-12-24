package cards

import "mtg-engine/model"

func commandSubadjunct() *model.OracleCard {
	return creatureCard(face("Command Subadjunct", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordVigilance)}},
			}},
		},
	}))
}
