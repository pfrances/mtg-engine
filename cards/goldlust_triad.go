package cards

import "mtg-engine/model"

func goldlustTriad() *model.OracleCard {
	treasure := model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 1) })
	return creatureCard(face("Goldlust Triad", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Myriad().Paragraph(2),
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), treasure).Paragraph(3),
		},
	}))
}
