package cards

import "mtg-engine/model"

func nivMizzetTheFiremind() *model.OracleCard {
	return creatureCard(face("Niv-Mizzet, the Firemind", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Draws(model.You()), model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), 1, targets...)
			})).Paragraph(2),
			model.ActivatedAbility{
				Cost:   model.Cost{Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
