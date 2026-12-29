package cards

import "mtg-engine/model"

func garruksPackleader() *model.OracleCard {
	return creatureCard(face("Garruk's Packleader", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(withPowerAtLeast(creatureYouControl(), 3)))), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionDraw}) {
					drawACard(ctx)
				}
			})).Paragraph(1),
		},
	}))
}
