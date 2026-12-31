package cards

import "mtg-engine/model"

func pathOfDiscovery() *model.OracleCard {
	return model.Permanent(face("Path of Discovery", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(creatureYouControl())), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				ctx.Explore(e.Object)
			})).Paragraph(1),
		},
	}))
}
