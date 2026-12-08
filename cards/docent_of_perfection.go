package cards

import "mtg-engine/model"

// Docent of Perfection {3}{U}{U} (Creature — Insect Horror, 5/4): Flying. Whenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token.
// Then if you control three or more Wizards, transform Docent of Perfection.
// Final Iteration (blue; Creature — Eldrazi Insect, 6/5): Flying. Wizards you control get +2/+1 and have flying.
// Whenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token.
func docentOfPerfection() *model.OracleCard {
	castSpell := model.Cast(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)}))
	docent := model.Permanent(model.CopiableValues{
		Name: "Docent of Perfection", ManaCost: mana(3, model.ColorBlue, model.ColorBlue),
		Oracle: "Flying\nWhenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token. Then if you control three or more Wizards, transform this creature.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Insect", "Horror"), Power: 5, Toughness: 4,
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Triggered: []model.TriggeredAbility{model.Whenever(castSpell, model.Do(func(ctx model.Ctx) {
			createWizard(ctx)
			if len(ctx.Permanents(youControl(wizard()))) >= 3 {
				ctx.Transform(ctx.Source())
			}
		})).Paragraph(2)},
	})
	iteration := model.Permanent(model.CopiableValues{
		Name: "Final Iteration", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Eldrazi", "Insect"), Power: 6, Toughness: 5,
		Oracle:         "Flying\nWizards you control get +2/+1 and have flying.\nWhenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token.",
		ColorIndicator: model.NewColors(model.ColorBlue), Keywords: model.NewKeywordSet(model.KeywordFlying),
		Triggered: []model.TriggeredAbility{model.Whenever(castSpell, model.Do(createWizard)).Paragraph(3)},
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.Subtypes.Has("Wizard")
			},
			Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}, model.ModifyPT{PT: model.PT{Power: 2, Toughness: 1}}},
		}}},
	})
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
