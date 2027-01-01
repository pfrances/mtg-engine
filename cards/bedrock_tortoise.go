package cards

import "mtg-engine/model"

func bedrockTortoise() *model.OracleCard {
	return model.PartlyWired(creatureCard(face("Bedrock Tortoise", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Condition: duringYourTurn, Effect: model.Continuous{
				Objects: model.Matching{Filter: creatureYouControl()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
		},
	})), "its second ability, by which creatures with toughness greater than power assign combat damage equal to their toughness: the engine has no effect on how combat damage is assigned (510.1a, #137)")
}
