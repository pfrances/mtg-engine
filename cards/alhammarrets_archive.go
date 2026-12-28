package cards

import "mtg-engine/model"

func alhammarretsArchive() *model.OracleCard {
	return model.Permanent(face("Alhammarret's Archive", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedLifeGain]{
				Text:    "If you would gain life, you gain twice that much life instead.",
				Applies: func(v model.View, e model.ProposedLifeGain) bool { return e.Player == v.You() },
				Modify: func(_ model.Replacing, e model.ProposedLifeGain) model.ProposedLifeGain {
					e.Amount *= 2
					return e
				},
			}}}}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDraw]{
				Text:    "If you would draw a card except the first one you draw in each of your draw steps, draw two cards instead.",
				Applies: func(v model.View, e model.ProposedDraw) bool { return e.Player == v.You() && !e.FirstOfDrawStep },
				Modify: func(_ model.Replacing, e model.ProposedDraw) model.ProposedDraw {
					e.Cards *= 2
					return e
				},
			}}}}},
		},
	}))
}
