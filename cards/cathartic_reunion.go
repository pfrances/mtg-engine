package cards

import "mtg-engine/model"

func catharticReunion() *model.OracleCard {
	return model.Sorcery(face("Cathartic Reunion", model.CopiableValues{
		AdditionalCost: model.Cost{Discard: model.NamedCost{N: 2, Filter: &model.ObjectFilter{}}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(3, ctx.You())
			})},
		},
	}))
}
