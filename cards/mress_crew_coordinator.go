package cards

import "mtg-engine/model"

func mRessCrewCoordinator() *model.OracleCard {
	return creatureCard(face("M'Ress, Crew Coordinator", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(officerToken(), 2) })).Paragraph(1),
		},
	}))
}
