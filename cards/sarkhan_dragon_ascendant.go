package cards

import "mtg-engine/model"

func sarkhanDragonAscendant() *model.OracleCard {
	return creatureCard(face("Sarkhan, Dragon Ascendant", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				// To behold a Dragon is to reveal a Dragon card from your hand or choose a Dragon you control (701.4a).
				dragons := append(ctx.Permanents(youControl(dragon())), ctx.Hand(ctx.You(), dragon())...)
				if beheld, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionReveal}, dragons); ok {
					ctx.Reveal(beheld) // a Dragon on the battlefield is seen by all already
					ctx.CreateTokens(model.TreasureToken(), 1)
				}
			})).Paragraph(1),
			model.Whenever(model.Enters(model.A(youControl(dragon()))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects([]model.ObjectID{ctx.Source()}),
					Mods: []model.Mod{
						model.AddSubtypes{Subtypes: model.ListOf(subtypeDragon)},
						model.AddKeywords{Keywords: keywords(model.KeywordFlying)},
					},
				})
			})).Paragraph(2),
		},
	}))
}
