package cards

import "mtg-engine/model"

// Haste
// Cascade (When you cast this spell, exile cards from the top of your library until you exile a nonland card that costs less. You may cast it without paying its mana cost. Put the exiled cards on the bottom in a random order.)
// The engine has no keyword cascade: its triggered ability is written out.
func bloodbraidElf() *model.OracleCard {
	return model.Permanent(face("Bloodbraid Elf", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordHaste),
		Abilities: []model.Ability{
			cascade().Paragraph(2),
		},
	}))
}
