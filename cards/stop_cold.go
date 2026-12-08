package cards

import "mtg-engine/model"

// Flash
// Enchant artifact or creature
// When this Aura enters, tap enchanted permanent.
// Enchanted permanent loses all abilities and doesn't untap during its controller's untap step.
// (Outlaws of Thunder Junction. The enters trigger and "doesn't untap" are left out: the engine has no effect that taps a permanent, and no untap restriction.)
func stopCold() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Stop Cold", ManaCost: mana(3, model.ColorBlue),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Enchant:  &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.LoseAll{}}}},
		},
	})
}
