package cards

import "mtg-engine/model"

func vraskasFall() *model.OracleCard {
	return model.Instant(face("Vraska's Fall", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				opponents := ctx.Opponents()
				ctx.SacrificeChosen(1, creatureOrPlaneswalker(), opponents...)
				ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
			})},
		},
	}))
}
