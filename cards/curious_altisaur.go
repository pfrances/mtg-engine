package cards

import "mtg-engine/model"

func curiousAltisaur() *model.OracleCard {
	dinosaur := youControl(model.ObjectFilter{Subtypes: model.ListOf("Dinosaur")})
	return creatureCard(face("Curious Altisaur", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.A(dinosaur), model.APlayer()), model.Do(drawACard)).Paragraph(2),
		},
	}))
}
