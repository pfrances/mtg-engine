package cards

import "mtg-engine/model"

func regalImperiosaur() *model.OracleCard {
	return creatureCard(face("Regal Imperiosaur", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Dinosaur")}))),
		},
	}))
}
