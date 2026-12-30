package cards

import "mtg-engine/model"

func dragonTempest() *model.OracleCard {
	flying := creatureYouControl()
	flying.Keywords = keywords(model.KeywordFlying)
	return model.Permanent(face("Dragon Tempest", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(flying)), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				gainUntilEndOfTurn(ctx, model.KeywordHaste, e.Object)
			})).Paragraph(1),
			model.WheneverThat(model.Enters(model.A(youControl(dragon()))), itDealsDamageToAnyTarget(dragonsYouControl)).Paragraph(2),
		},
	}))
}
