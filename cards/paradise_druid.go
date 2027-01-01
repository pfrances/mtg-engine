package cards

import "mtg-engine/model"

func paradiseDruid() *model.OracleCard {
	return creatureCard(face("Paradise Druid", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Condition: sourceUntapped, Effect: model.Continuous{
				Objects: model.Matching{Filter: this()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
