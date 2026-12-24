package cards

import "mtg-engine/model"

func nullProfusion() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Null Profusion", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.SkipStep("Skip your draw step.", model.You(), model.StepDraw)}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SetMaximumHandSize{Players: model.You(), N: 2}}}}},
		},
	})),
		`"Whenever you play a card, draw a card", which needs an event for a land played (305.1) next to the one for a spell cast`,
	)
}
