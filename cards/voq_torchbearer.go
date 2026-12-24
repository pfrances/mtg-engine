package cards

import "mtg-engine/model"

func voqTorchbearer() *model.OracleCard {
	return model.Permanent(face("Voq, Torchbearer", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{model.MayEnterAsCopyOfCard(
			"You may have Voq enter as a copy of a creature card in a graveyard, except he's a Klingon Spy in addition to his other types and has menace.",
			creature(), func(v *model.CopiableValues) {
				addSubtypes(v, "Klingon", "Spy")
				v.Keywords |= model.NewKeywordSet(model.KeywordMenace) // 707.9a
			},
		)},
	}))
}
