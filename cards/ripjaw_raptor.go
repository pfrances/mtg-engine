package cards

import "mtg-engine/model"

func ripjawRaptor() *model.OracleCard {
	return creatureCard(face("Ripjaw Raptor", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(thisIsDealtDamage(), model.Do(drawACard)).Paragraph(1)},
	}))
}
