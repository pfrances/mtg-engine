package cards

import "mtg-engine/model"

func howlingMine() *model.OracleCard {
	return model.Permanent(face("Howling Mine", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(
				model.BeginningOf(model.APlayer(), model.StepDraw).If(func(v model.View, _ model.StepBegan) bool { return !v.Object(v.Source()).Tapped }),
				model.DoThat(func(ctx model.Ctx, began model.StepBegan) { ctx.Draw(1, began.Active) }),
			).Paragraph(1),
		},
	}))
}
