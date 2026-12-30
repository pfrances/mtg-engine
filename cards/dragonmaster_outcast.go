package cards

import "mtg-engine/model"

func dragonmasterOutcast() *model.OracleCard {
	sixLands := func(v model.View, _ model.StepBegan) bool { return len(v.Permanents(youControl(land()))) >= 6 }
	return creatureCard(face("Dragonmaster Outcast", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep).If(sixLands),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(dragonToken(5), 1) })).Paragraph(1),
		},
	}))
}
