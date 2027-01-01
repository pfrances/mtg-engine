package cards

import "mtg-engine/model"

// birdToken is a 1/1 white Bird creature token with flying.
func birdToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), "Bird").With(model.KeywordFlying)
}

func falconAndRedwing() *model.OracleCard {
	return creatureCard(face("Falcon and Redwing", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				ctx.CreateTokens(birdToken(), combatDamageDealt(dealt))
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
		},
	}))
}
