package cards

import "mtg-engine/model"

func leylineOfSanctity() *model.OracleCard {
	return model.Permanent(face("Leyline of Sanctity", model.CopiableValues{
		MayBeginOnBattlefield: true,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.PlayerKeywords{Players: model.You(), Keywords: keywords(model.KeywordHexproof)}}}}},
		},
	}))
}
