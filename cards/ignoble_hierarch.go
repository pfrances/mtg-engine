package cards

import "mtg-engine/model"

func ignobleHierarch() *model.OracleCard {
	return model.Permanent(face("Ignoble Hierarch", model.CopiableValues{
		Abilities: []model.Ability{
			model.Exalted().Paragraph(1),
			model.AddsMana(one(black)),
			model.AddsMana(one(red)),
			model.AddsMana(one(green)),
		},
	}))
}
