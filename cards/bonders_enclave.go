package cards

import "mtg-engine/model"

func bondersEnclave() *model.OracleCard {
	return model.Permanent(face("Bonders' Enclave", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ActivatedAbility{
				Cost:      model.Cost{Mana: cost(3), Tap: true},
				Condition: youControlA(withPowerAtLeast(creature(), 4)),
				Effect:    model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	}))
}
