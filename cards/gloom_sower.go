package cards

import "mtg-engine/model"

func gloomSower() *model.OracleCard {
	return creatureCard(face("Gloom Sower", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesBlocked(model.This(), model.A(creature())), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				b, _ := blocks.First()
				ctx.LoseLife(2, ctx.Object(b.Blocker).Controller)
				ctx.GainLife(2, ctx.You())
			})).Paragraph(1),
		},
	}))
}
