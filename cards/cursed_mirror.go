package cards

import "mtg-engine/model"

func cursedMirror() *model.OracleCard {
	return model.Permanent(face("Cursed Mirror", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorRed)),
			model.MayEnterAsCopyUntil(model.UntilEndOfTurn,
				"As this artifact enters, you may have it become a copy of any creature on the battlefield until end of turn, except it has haste.",
				creature(), func(v *model.CopiableValues) { v.Keywords |= keywords(model.KeywordHaste) }, // 707.9a
			),
		},
	}))
}
