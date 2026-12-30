package cards

import "mtg-engine/model"

func vedalkenArchmage() *model.OracleCard {
	return creatureCard(face("Vedalken Archmage", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.Cast(model.You(), model.A(artifact())), model.Do(drawACard)).Paragraph(1)},
	}))
}
