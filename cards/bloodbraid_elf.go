package cards

import "mtg-engine/model"

// The engine has no keyword cascade: its triggered ability is written out.
func bloodbraidElf() *model.OracleCard {
	return model.Permanent(face("Bloodbraid Elf", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordHaste),
		Abilities: []model.Ability{
			cascade().Paragraph(2),
		},
	}))
}
