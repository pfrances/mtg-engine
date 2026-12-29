package cards

import "mtg-engine/model"

func ezriDaxNewlyJoined() *model.OracleCard {
	const name = "Ezri Dax, Newly Joined"
	return model.Permanent(face(name, model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{model.MayEnterAsCopyOfCard(
			"You may have Ezri Dax enter as a copy of any creature card in your graveyard that was put there from the battlefield this turn, except her name is Ezri Dax, Newly Joined and she's a legendary Trill in addition to her other types.",
			youOwn(diedThisTurn(creature())),
			func(v *model.CopiableValues) {
				v.Name = name
				v.Supertypes |= model.NewSupertypeSet(model.SupertypeLegendary)
				addSubtypes(v, "Trill")
			},
		)},
	}))
}
