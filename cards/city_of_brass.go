package cards

import "mtg-engine/model"

func cityOfBrass() *model.OracleCard {
	return model.Permanent(face("City of Brass", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BecomesTapped(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayer(ctx.You()))
			})).Paragraph(1),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
