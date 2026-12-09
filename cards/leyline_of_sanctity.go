package cards

import "mtg-engine/model"

func leylineOfSanctity() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Leyline of Sanctity", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.PlayerKeywords{Players: model.You(), Keywords: keywords(model.KeywordHexproof)}}}}},
		},
	})), "beginning the game with it on the battlefield from the opening hand (103.6), an action the engine offers for no card")
}
