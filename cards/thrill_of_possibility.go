package cards

import "mtg-engine/model"

func thrillOfPossibility() *model.OracleCard {
	return model.Instant(face("Thrill of Possibility", model.CopiableValues{
		AdditionalCost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(2, ctx.You())
		})}},
	}))
}
