package cards

import "mtg-engine/model"

func reclamationSpecialist() *model.OracleCard {
	return model.Permanent(face("Reclamation Specialist", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1), SacrificeN: model.NamedCost{N: 1, Filter: new(artifactCreature())}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
