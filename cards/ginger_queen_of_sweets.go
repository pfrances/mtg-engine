package cards

import "mtg-engine/model"

func gingerQueenOfSweets() *model.OracleCard {
	return model.Permanent(face("Ginger, Queen of Sweets", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(1),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: model.Generic(2), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(6, ctx.You()) }),
			},
			model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep).If(func(v model.View, _ model.StepBegan) bool { return youreTheMonarch(v) }),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(gingerbrute(), 1) })).Paragraph(3), // the card of that name (111.11)
		},
	}))
}
