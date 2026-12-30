package cards

import "mtg-engine/model"

func researchThief() *model.OracleCard {
	return creatureCard(face("Research Thief", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash, model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.A(artifactCreatureYouControl()), model.APlayer()), model.Do(drawACard)).Paragraph(3),
		},
	}))
}
