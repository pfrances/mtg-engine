package cards

import "mtg-engine/model"

func bloodletterOfAclazotz() *model.OracleCard {
	return creatureCard(face("Bloodletter of Aclazotz", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedLifeLoss]{
				Text: "If an opponent would lose life during your turn, they lose twice that much life instead.",
				Applies: func(v model.View, e model.ProposedLifeLoss) bool {
					return v.ActivePlayer() == v.You() && model.AnOpponent().Matches(v, e.Player)
				},
				Modify: func(_ model.Replacing, e model.ProposedLifeLoss) model.ProposedLifeLoss {
					e.Amount *= 2
					return e
				},
			}}}}},
		},
	}))
}
