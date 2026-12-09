package cards

import "mtg-engine/model"

// Flying
// Nightmare's power and toughness are each equal to the number of Swamps you control.
func nightmare() *model.OracleCard {
	return creatureCard(face("Nightmare", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int {
				return len(v.Permanents(youControl(model.ObjectFilter{Subtypes: model.ListOf("Swamp")})))
			}),
		},
	}))
}
