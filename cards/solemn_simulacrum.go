package cards

import "mtg-engine/model"

func solemnSimulacrum() *model.OracleCard {
	return creatureCard(face("Solemn Simulacrum", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(mayFetchATappedBasicLand)).Paragraph(1),
			model.Whenever(model.Dies(model.This()), model.Do(mayDrawACard)).Paragraph(2),
		},
	}))
}
