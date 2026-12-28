package cards

import (
	"slices"

	"mtg-engine/model"
)

func feveredVisions() *model.OracleCard {
	return model.Permanent(face("Fevered Visions", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.BeginningOf(model.APlayer(), model.StepEnd), model.DoThat(func(ctx model.Ctx, began model.StepBegan) {
				ctx.Draw(1, began.Active)
				if slices.Contains(ctx.Opponents(), began.Active) && len(ctx.Hand(began.Active, model.ObjectFilter{})) >= 4 {
					ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(began.Active))
				}
			})).Paragraph(1),
		},
	}))
}
