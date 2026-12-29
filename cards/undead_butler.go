package cards

import "mtg-engine/model"

func undeadButler() *model.OracleCard {
	return creatureCard(face("Undead Butler", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Mill(3, ctx.You()) })).Paragraph(1),
			model.WheneverThat(model.Dies(model.This()), func(died model.List[model.LeftZone]) model.Effect {
				return model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
					return model.Do(func(ctx model.Ctx) {
						left, ok := died.First()
						if ok && ctx.May(ctx.You(), model.Purpose{Action: model.ActionExile}) && len(ctx.Exile(left.Became)) > 0 {
							trigger(ctx)
						}
					})
				}, "when you do", returnACreatureCardFromYourGraveyard())
			}).Paragraph(2),
		},
	}))
}
