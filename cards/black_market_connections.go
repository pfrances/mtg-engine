package cards

import "mtg-engine/model"

// shapeshifterToken is a 3/2 colorless Shapeshifter creature token with changeling.
func shapeshifterToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Shapeshifter Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Shapeshifter"),
		Power: 3, Toughness: 2, Abilities: []model.Ability{changeling()},
	})
}

func blackMarketConnections() *model.OracleCard {
	return model.Permanent(face("Black Market Connections", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepPrecombatMain), model.Choose(1, 3, // 505.1a: the first main phase
				model.NewMode("Sell Contraband — Create a Treasure token. You lose 1 life.", model.Do(func(ctx model.Ctx) {
					ctx.CreateTokens(model.TreasureToken(), 1)
					ctx.LoseLife(1, ctx.You())
				})),
				model.NewMode("Buy Information — Draw a card. You lose 2 life.", model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					ctx.LoseLife(2, ctx.You())
				})),
				model.NewMode("Hire a Mercenary — Create a 3/2 colorless Shapeshifter creature token with changeling. You lose 3 life.", model.Do(func(ctx model.Ctx) {
					ctx.CreateTokens(shapeshifterToken(), 1)
					ctx.LoseLife(3, ctx.You())
				})),
			)).Paragraph(1),
		},
	}))
}
