package cards

import "mtg-engine/model"

func exploration() *model.OracleCard {
	return model.Permanent(face("Exploration", model.CopiableValues{
		Abilities: []model.Ability{additionalLandPlays(1)},
	}))
}

// additionalLandPlays returns "You may play [n] additional lands on each of your turns" (305.2): a land is played on no other turn (305.3).
func additionalLandPlays(n int) model.Static {
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AdditionalLandPlays{Players: model.You(), N: n}}}}}
}
