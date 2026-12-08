package cards

import "mtg-engine/model"

// During your turn, creatures you control have hexproof.
// Each creature you control with toughness greater than its power assigns combat damage equal to its toughness rather than its power.
// (The Lost Caverns of Ixalan.)
// TODO(#137): the second ability, which the engine has no effect for: how combat damage is assigned (510.1a).
func bedrockTortoise() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Bedrock Tortoise", ManaCost: cost(3, green),
		Oracle: "During your turn, creatures you control have hexproof.\n" +
			"Each creature you control with toughness greater than its power assigns combat damage equal to its toughness rather than its power.",
		Subtypes: model.ListOf("Turtle"), Power: 0, Toughness: 6,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.ControllerYou,
					Where: func(v model.View, _ model.Object) bool { return v.Players()[0] == v.You() }, // during your turn
				}},
				Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
		},
	})
}
