package cards

import "mtg-engine/model"

func staffOfTheStoryteller() *model.OracleCard {
	return model.Permanent(face("Staff of the Storyteller", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(spiritToken(), 1) })).Paragraph(1),
			model.Whenever(model.Creates(model.You(), model.OneOrMore(creature())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindStory, 1, ctx.Source())
			})).Paragraph(2),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(0, white), Tap: true, RemoveCounters: model.CounterCost{Kind: model.CounterKindStory, N: 1}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
