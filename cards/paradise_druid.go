package cards

import "mtg-engine/model"

func paradiseDruid() *model.OracleCard {
	return creatureCard(face("Paradise Druid", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(this(), func(_ model.View, o model.Object) bool { return !o.Tapped })},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
