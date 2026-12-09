package cards

import "mtg-engine/model"

// Docent of Perfection: Flying. Whenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token.
// Then if you control three or more Wizards, transform Docent of Perfection.
// Final Iteration: Flying. Wizards you control get +2/+1 and have flying.
// Whenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token.
func docentOfPerfection() *model.OracleCard {
	castSpell := model.Cast(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)}))
	docent := model.Permanent(face("Docent of Perfection", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(castSpell, model.Do(func(ctx model.Ctx) {
				createWizard(ctx)
				if len(ctx.Permanents(youControl(wizard()))) >= 3 {
					ctx.Transform(ctx.Source())
				}
			})).Paragraph(2),
		},
	}))
	iteration := model.Permanent(face("Final Iteration", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf("Wizard"), Controller: model.You()}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}, model.ModifyPT{PT: model.PT{Power: 2, Toughness: 1}}},
			}},
			model.Whenever(castSpell, model.Do(createWizard)).Paragraph(3),
		},
	}))
	return model.NonmodalDFC(docent, iteration)
}

func wizard() model.ObjectFilter { return model.ObjectFilter{Subtypes: model.ListOf("Wizard")} }

// createWizard is "create a 1/1 blue Human Wizard creature token".
func createWizard(ctx model.Ctx) {
	ctx.CreateTokens(model.Permanent(model.CopiableValues{
		Name: "Human Wizard Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Wizard"), Power: 1, Toughness: 1,
		ColorIndicator: model.NewColors(model.ColorBlue),
	}), 1)
}
