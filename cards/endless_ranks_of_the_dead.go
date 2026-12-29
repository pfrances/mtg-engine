package cards

import "mtg-engine/model"

func endlessRanksOfTheDead() *model.OracleCard {
	return model.Permanent(face("Endless Ranks of the Dead", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(zombieToken(), len(ctx.Permanents(youControl(zombie())))/2)
			})).Paragraph(1),
		},
	}))
}
