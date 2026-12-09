package cards

import "mtg-engine/model"

// Ward {2}
// Harmonious Grovestrider's power and toughness are each equal to the number of lands you control.
func harmoniousGrovestrider() *model.OracleCard {
	return creatureCard(face("Harmonious Grovestrider", model.CopiableValues{
		Abilities: []model.Ability{
			model.Ward(cost(2)).Paragraph(1),
			model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Permanents(youControl(land()))) }),
		},
	}))
}
