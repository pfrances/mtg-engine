package cards

import "mtg-engine/model"

func visceraSeer() *model.OracleCard {
	return model.Permanent(face("Viscera Seer", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: new(creature())}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }),
			},
		},
	}))
}
