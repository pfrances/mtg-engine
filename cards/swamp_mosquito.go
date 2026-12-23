package cards

import "mtg-engine/model"

func swampMosquito() *model.OracleCard {
	return creatureCard(face("Swamp Mosquito", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.AttacksAndIsntBlocked(model.This()), model.DoThat(func(ctx model.Ctx, attacks model.List[model.BecameUnblocked]) {
				a, _ := attacks.First()
				ctx.GetCounters(model.CounterKindPoison, 1, a.Defending)
			})).Paragraph(2),
		},
	}))
}
