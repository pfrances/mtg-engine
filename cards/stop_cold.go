package cards

import "mtg-engine/model"

// Flash
// Enchant artifact or creature
// When this Aura enters, tap enchanted permanent.
// Enchanted permanent loses all abilities and doesn't untap during its controller's untap step.
// (Outlaws of Thunder Junction.)
func stopCold() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Stop Cold", ManaCost: mana(3, model.ColorBlue),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Enchant:  &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)},
		Oracle:   "Flash\nEnchant artifact or creature\nWhen this Aura enters, tap enchanted permanent.\nEnchanted permanent loses all abilities and doesn't untap during its controller's untap step.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Tap(ctx.Object(ctx.Source()).AttachedTo) })).Paragraph(3),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.LoseAll{}},
				Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mod: model.DoesntUntap{}}},
			}},
		},
	})
}
