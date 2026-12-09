package cards

import "mtg-engine/model"

func vengefulTownsfolk() *model.OracleCard {
	return model.Permanent(face("Vengeful Townsfolk", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.OneOrMore(another(creature())).ControlledBy(model.You())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
		},
	}))
}
