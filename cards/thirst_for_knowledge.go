package cards

import "mtg-engine/model"

func thirstForKnowledge() *model.OracleCard {
	return model.Instant(face("Thirst for Knowledge", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(3, ctx.You())
				if len(ctx.Hand(ctx.You(), artifact())) > 0 && ctx.May(ctx.You(), model.Purpose{Action: model.ActionDiscard}) {
					ctx.Discard(model.Discarding{N: 1, Filter: artifact()}, ctx.You())
					return
				}
				ctx.Discard(model.Discarding{N: 2}, ctx.You())
			})},
		},
	}))
}
