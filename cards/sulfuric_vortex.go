package cards

import "mtg-engine/model"

func sulfuricVortex() *model.OracleCard {
	return model.Permanent(face("Sulfuric Vortex", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.BeginningOf(model.APlayer(), model.StepUpkeep), model.DoThat(func(ctx model.Ctx, begun model.StepBegan) {
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayers(begun.Active)...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedLifeGain]{
				Text:    "If a player would gain life, that player gains no life instead.",
				Applies: func(model.View, model.ProposedLifeGain) bool { return true },
				Modify: func(_ model.Replacing, e model.ProposedLifeGain) model.ProposedLifeGain {
					e.Amount = 0
					return e
				},
			}}}}},
		},
	}))
}
