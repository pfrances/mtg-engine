package cards

import "mtg-engine/model"

func ambitionsCost() *model.OracleCard {
	return model.Sorcery(face("Ambition's Cost", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			youDrawAndLose(ctx, 3)
		})}},
	}))
}
