package cards

import "mtg-engine/model"

func sepharaSkysBlade() *model.OracleCard {
	fliers := youControl(creature())
	fliers.Keywords = keywords(model.KeywordFlying)
	return creatureCard(face("Sephara, Sky's Blade", model.CopiableValues{
		Keywords:         keywords(model.KeywordFlying, model.KeywordLifelink),
		AlternativeCosts: []model.AlternativeCost{model.RatherThanPayingManaCost(model.Cost{Mana: cost(0, model.ColorWhite), TapUntapped: model.NamedCost{N: 4, Filter: &fliers}})},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: another(fliers)}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}}}},
		},
	}))
}
