package cards

import "mtg-engine/model"

func roLarenDoubleAgent() *model.OracleCard {
	return creatureCard(face("Ro Laren, Double Agent", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{
					Mana:    model.ManaCost{Generic: 1},
					Tap:     true,
					Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}},
				},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
