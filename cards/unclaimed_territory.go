package cards

import "mtg-engine/model"

func unclaimedTerritory() *model.OracleCard {
	return model.Permanent(face("Unclaimed Territory", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseTypeOfLand),
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Only: creatureSpellsOfChosenType}},
		},
	}))
}
