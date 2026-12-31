package cards

import "mtg-engine/model"

func jarvisEarthsMightiestButler() *model.OracleCard {
	return creatureCard(face("Jarvis, Earth's Mightiest Butler", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.Cast(model.You(), model.A(hero())), model.Do(drawACard)).Paragraph(1)},
	}))
}
