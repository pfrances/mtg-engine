package cards

import "mtg-engine/model"

func beastWhisperer() *model.OracleCard {
	return creatureCard(face("Beast Whisperer", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.Cast(model.You(), model.A(creature())), model.Do(drawACard)).Paragraph(1)},
	}))
}
