package cards

import "mtg-engine/model"

func verdantSunsAvatar() *model.OracleCard {
	return creatureCard(face("Verdant Sun's Avatar", model.CopiableValues{
		Abilities: []model.Ability{
			// It is a creature you control as it enters, so "this creature or another" is one of yours entering.
			model.WheneverThat(model.Enters(model.A(creatureYouControl())), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				ctx.GainLife(ctx.Object(e.Object).Toughness, ctx.You())
			})).Paragraph(1),
		},
	}))
}
