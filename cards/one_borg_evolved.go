package cards

import "mtg-engine/model"

func oneBorgEvolved() *model.OracleCard {
	return creatureCard(face("One, Borg Evolved", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods: []model.Mod{
					model.AddKeywords{Keywords: keywords(model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordVigilance, model.KeywordMenace, model.KeywordLifelink)},
					model.GrantAbility{Ability: model.Ward(cost(2))},
				},
			}},
		},
	}))
}
