package cards

import "mtg-engine/model"

func darksteelJuggernaut() *model.OracleCard {
	return creatureCard(face("Darksteel Juggernaut", model.CopiableValues{
		Keywords: keywords(model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(artifactsYouControl),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.AttacksIfAble{}}}}},
		},
	}))
}
