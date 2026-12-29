package cards

import "mtg-engine/model"

func infernalIdol() *model.OracleCard {
	return model.Permanent(face("Infernal Idol", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(black)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, black, black), Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					youDrawAndLose(ctx, 2)
				}),
			},
		},
	}))
}
