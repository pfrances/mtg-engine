package cards

import "mtg-engine/model"

func chiefKyleTransporterTech() *model.OracleCard {
	return creatureCard(face("Chief Kyle, Transporter Tech", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.On(model.UpTo(1, model.TargetPermanent(another(creatureYouControl()))),
				exileUntilNextEndStep)).Paragraph(1),
		},
	}))
}
