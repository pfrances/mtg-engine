package cards

import "mtg-engine/model"

func platinumAngel() *model.OracleCard {
	return creatureCard(face("Platinum Angel", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Mod: model.CantLoseGame{Players: model.You()}},
				{Mod: model.CantWinGame{Players: model.AnOpponent()}},
			}}},
		},
	}))
}
