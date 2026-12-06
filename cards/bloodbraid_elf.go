package cards

import "mtg-engine/model"

// Haste
// Cascade (When you cast this spell, exile cards from the top of your library until you exile a nonland card that costs less. You may cast it without paying its mana cost. Put the exiled cards on the bottom in a random order.)
// The engine has no keyword cascade: its triggered ability is written out.
func bloodbraidElf() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Bloodbraid Elf", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1, model.ColorGreen: 1}, Generic: 2},
		Oracle: "Haste (This creature can attack and {T} as soon as it comes under your control.)\nCascade (When you cast this spell, exile cards from the top of your library until you exile a nonland card that costs less. You may cast it without paying its mana cost. Put the exiled cards on the bottom in a random order.)",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elf", "Berserker"), Power: 3, Toughness: 2,
		Keywords:  model.NewKeywordSet(model.KeywordHaste),
		Triggered: []model.TriggeredAbility{cascade().Paragraph(2)},
	})
}
