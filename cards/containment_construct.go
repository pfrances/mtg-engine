package cards

import "mtg-engine/model"

func containmentConstruct() *model.OracleCard {
	return creatureCard(face("Containment Construct", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Discards(model.You(), model.A(model.ObjectFilter{})), mayExileThatCardToPlay(model.UntilEndOfTurn)).Paragraph(1),
		},
	}))
}
