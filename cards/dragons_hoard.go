package cards

import "mtg-engine/model"

func dragonsHoard() *model.OracleCard {
	return model.Permanent(face("Dragon's Hoard", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(dragon()))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindGold, 1, ctx.Source())
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost:   model.Cost{Tap: true, RemoveCounters: model.CounterCost{Kind: model.CounterKindGold, N: 1}},
				Effect: model.Do(drawACard),
			},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
