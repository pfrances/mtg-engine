package cards

import "mtg-engine/model"

func shieldmatesBlessing() *model.OracleCard {
	return model.Instant(face("Shieldmate's Blessing", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				for _, t := range targets {
					ctx.Create(model.UntilEndOfTurn, model.PreventTheNext("Prevent the next 3 damage that would be dealt to it this turn.", 3, t))
				}
			})},
		},
	}))
}
