package cards

import "mtg-engine/model"

func sinsOfTheFather() *model.OracleCard {
	return model.Permanent(face("Sins of the Father", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, nontoken(creature()), ctx.Opponents()...)
			})).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(klingonWarriorToken(), len(ctx.Opponents())) })).Paragraph(3),
			model.Chapter(3, model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				creatures := 0
				for _, p := range players {
					for _, id := range model.Became(ctx.Exile(ctx.Graveyard(p, model.ObjectFilter{})...)) {
						if ctx.Object(id).Types.Has(model.CardTypeCreature) {
							creatures++
						}
					}
				}
				ctx.LoseLife(creatures, ctx.Opponents()...)
			})).Paragraph(4),
		},
	}))
}
