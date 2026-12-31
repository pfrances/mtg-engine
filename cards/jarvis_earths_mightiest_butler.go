package cards

import "mtg-engine/model"

func jarvisEarthsMightiestButler() *model.OracleCard {
	heroSpell := model.ObjectFilter{Subtypes: model.ListOf(subtypeHero)}
	return creatureCard(face("Jarvis, Earth's Mightiest Butler", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(model.Cast(model.You(), model.A(heroSpell)), model.Do(drawACard)).Paragraph(1)},
	}))
}
