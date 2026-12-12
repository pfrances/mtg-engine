package cards

import "mtg-engine/model"

func swiftfootBoots() *model.OracleCard {
	return model.Permanent(face("Swiftfoot Boots", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof, model.KeywordHaste)}}}},
			model.Equip(model.Cost{Mana: cost(1)}),
		},
	}))
}
