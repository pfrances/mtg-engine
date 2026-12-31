package cards

import "mtg-engine/model"

func anointedProcession() *model.OracleCard {
	return model.Permanent(face("Anointed Procession", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedTokens]{
				Text:    "If an effect would create one or more tokens under your control, it creates twice that many of those tokens instead.",
				Applies: func(v model.View, t model.ProposedTokens) bool { return t.Player == v.You() },
				Modify:  func(_ model.Replacing, t model.ProposedTokens) model.ProposedTokens { return t.Times(2) },
			}}}}},
		},
	}))
}
