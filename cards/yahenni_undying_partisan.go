package cards

import "mtg-engine/model"

func yahenniUndyingPartisan() *model.OracleCard {
	return model.Permanent(face("Yahenni, Undying Partisan", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(anOpponentControls(creature()))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: new(another(creature()))}},
				Effect: model.Do(func(ctx model.Ctx) {
					gainUntilEndOfTurn(ctx, model.KeywordIndestructible, ctx.Source())
				}),
			},
		},
	}))
}
