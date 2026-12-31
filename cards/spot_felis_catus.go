package cards

import "mtg-engine/model"

func spotFelisCatus() *model.OracleCard {
	// "Spot or another nontoken legendary permanent you control": Spot entering is its trigger even as a token, so two abilities of one paragraph (603.2).
	feed := model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.FoodToken(), 1) })
	anotherLegend := youControl(another(nontoken(model.ObjectFilter{Supertypes: model.NewSupertypeSet(model.SupertypeLegendary)})))
	return creatureCard(face("Spot, Felis catus", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), feed).Paragraph(1),
			model.Whenever(model.Enters(model.A(anotherLegend)), feed).Paragraph(1),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(4), SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Subtypes: model.ListOf("Food")}}},
				Effect: model.On(model.TargetPermanent(artifact()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) }),
			},
		},
	}))
}
