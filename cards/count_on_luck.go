package cards

import "mtg-engine/model"

func countOnLuck() *model.OracleCard {
	return model.Permanent(face("Count on Luck", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				exileTopToPlay(ctx, 1, model.UntilEndOfTurn)
			})).Paragraph(1),
		},
	}))
}
