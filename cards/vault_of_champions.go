package cards

import "mtg-engine/model"

func vaultOfChampions() *model.OracleCard {
	return model.Permanent(face("Vault of Champions", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnlessOpponents("This land enters tapped unless you have two or more opponents.", 2),
			model.AddsMana(one(white)),
			model.AddsMana(one(black)),
		},
	}))
}
