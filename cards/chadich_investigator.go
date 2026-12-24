package cards

import "mtg-engine/model"

func chaDIchInvestigator() *model.OracleCard {
	return creatureCard(face("Cha'DIch Investigator", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(klingonWarriorToken(), 1) })).Paragraph(1),
		},
	}))
}
