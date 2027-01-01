package cards

import "mtg-engine/model"

func madameHydra() *model.OracleCard {
	return creatureCard(face("Madame Hydra", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(villain())), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(villainToken(), 1) })).Paragraph(1),
		},
	}))
}

// villainToken is a 2/1 black Villain creature token with menace.
func villainToken() model.Token {
	return model.CreatureToken(2, 1, model.NewColors(model.ColorBlack), subtypeVillain).With(model.KeywordMenace)
}
