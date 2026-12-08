package cards

import "mtg-engine/model"

// Ward {2}
// Harmonious Grovestrider's power and toughness are each equal to the number of lands you control.
func harmoniousGrovestrider() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Harmonious Grovestrider", ManaCost: cost(3, green, green), Subtypes: model.ListOf("Beast"),
		Oracle: "Ward {2} (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)\n" +
			"Harmonious Grovestrider's power and toughness are each equal to the number of lands you control.",
		Abilities: []model.Ability{
			model.Ward(cost(2)).Paragraph(1),
			model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Permanents(youControl(land()))) }),
		},
	})
}
