package cards

import "mtg-engine/model"

// Flying
// Nightmare's power and toughness are each equal to the number of Swamps you control.
func nightmare() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Nightmare", ManaCost: cost(5, black), Subtypes: model.ListOf("Nightmare", "Horse"), Keywords: keywords(model.KeywordFlying),
		Oracle: "Flying (This creature can't be blocked except by creatures with flying or reach.)\nNightmare's power and toughness are each equal to the number of Swamps you control.",
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int {
				return len(v.Permanents(youControl(model.ObjectFilter{Subtypes: model.ListOf("Swamp")})))
			}),
		},
	})
}
