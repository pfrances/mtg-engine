package cards

import "mtg-engine/model"

func doorOfDestinies() *model.OracleCard {
	return model.Permanent(face("Door of Destinies", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseType),
			model.Whenever(model.Cast(model.You(), model.A(ofChosenType(model.ObjectFilter{}))), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindCharge, 1, ctx.Source())
			})).Paragraph(2),
			creaturesOfChosenTypeGet(model.Dynamic(func(v model.View, _ model.Object) model.PT {
				n := v.Object(v.Source()).Counters.Of(model.CounterKindCharge)
				return model.PT{Power: n, Toughness: n}
			})),
		},
	}))
}
