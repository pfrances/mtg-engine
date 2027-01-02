package cards

import "mtg-engine/model"

func monaLisaScienceGeek() *model.OracleCard {
	return creatureCard(face("Mona Lisa, Science Geek", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.ManaAbility{
				Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor,
				Amount: func(v model.View) int { return v.Object(v.Source()).Power },
			},
		},
	}))
}
