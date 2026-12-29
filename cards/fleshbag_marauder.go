package cards

import "mtg-engine/model"

func fleshbagMarauder() *model.OracleCard {
	return creatureCard(face("Fleshbag Marauder", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, creature(), ctx.Players()...)
			})).Paragraph(1),
		},
	}))
}
