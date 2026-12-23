package cards

import "mtg-engine/model"

func rout() *model.OracleCard {
	return model.Sorcery(face("Rout", model.CopiableValues{
		OptionalCosts: []model.OptionalCost{{Extra: cost(2), AsThoughFlash: true}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(creature())...) })},
		},
	}))
}
