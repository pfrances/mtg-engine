package cards

import "mtg-engine/model"

func tomeOfLegends() *model.OracleCard {
	// "Your commander" is the one you own, whoever controls it (903.3).
	yourCommander := model.A(youOwn(commander()))
	addAPage := model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPage, 1, ctx.Source()) })
	return model.Permanent(face("Tome of Legends", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithCounters("This artifact enters with a page counter on it.", model.CounterKindPage, 1),
			// "Enters or attacks" is two trigger events, so two abilities of one paragraph (603.2).
			model.Whenever(model.Enters(yourCommander), addAPage).Paragraph(2),
			model.Whenever(model.Attacks(yourCommander), addAPage).Paragraph(2),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), Tap: true, RemoveCounters: model.CounterCost{Kind: model.CounterKindPage, N: 1}},
				Effect: model.Do(drawACard),
			},
		},
	}))
}
