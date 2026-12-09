package cards

import "mtg-engine/model"

func harmoniousGrovestrider() *model.OracleCard {
	return creatureCard(face("Harmonious Grovestrider", model.CopiableValues{
		Abilities: []model.Ability{
			model.Ward(cost(2)).Paragraph(1),
			model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Permanents(youControl(land()))) }),
		},
	}))
}
