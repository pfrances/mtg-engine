package cards

import "mtg-engine/model"

func franticSearch() *model.OracleCard {
	return model.Instant(face("Frantic Search", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(2, ctx.You())
				ctx.Discard(model.Discarding{N: 2}, ctx.You())
				ctx.Untap(ctx.ChooseSome(ctx.You(), model.Purpose{}, 0, 3, ctx.Permanents(land()))...)
			})},
		},
	}))
}
