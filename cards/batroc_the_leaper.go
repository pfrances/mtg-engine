package cards

import "mtg-engine/model"

func batrocTheLeaper() *model.OracleCard {
	const enters = "Batroc enters with a +1/+1 counter on him for each time he was kicked."
	kicked := func(v model.View) int { return v.Object(v.Source()).OptionalPaid.Kicked }
	return model.Permanent(face("Batroc the Leaper", model.CopiableValues{
		OptionalCosts: []model.OptionalCost{model.Multikicker(cost(2))},
		Abilities: []model.Ability{
			model.EntersWithKickerCounters(enters, model.CounterKindPlusOnePlusOne),
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(kicked, model.AnyTarget()), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), ctx.Object(ctx.Source()).Power, targets...)
			})).Paragraph(3),
		},
	}))
}
