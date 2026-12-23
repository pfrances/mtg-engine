package cards

import "mtg-engine/model"

func loyalSentry() *model.OracleCard {
	return creatureCard(face("Loyal Sentry", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Blocks(model.This(), model.A(creature())), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				b, _ := blocks.First()
				ctx.Destroy(b.Attacker, ctx.Source())
			})).Paragraph(1),
		},
	}))
}
