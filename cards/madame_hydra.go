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
func villainToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Villain Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypeVillain),
		Power: 2, Toughness: 1, ColorIndicator: model.NewColors(model.ColorBlack), Keywords: keywords(model.KeywordMenace),
	})
}
