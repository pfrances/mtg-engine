package cards

import "mtg-engine/model"

func qonosQuartermaster() *model.OracleCard {
	return creatureCard(face("Qo'noS Quartermaster", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(addOneManaOfAnyColorUntilEndOfTurn)).Paragraph(2),
		},
	}))
}
