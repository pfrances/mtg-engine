package cards

import "mtg-engine/model"

func drPulaskiCynicalClinician() *model.OracleCard {
	return creatureCard(face("Dr. Pulaski, Cynical Clinician", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), youGainLife(4)).Paragraph(1),
		},
	}))
}
