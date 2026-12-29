package cards

import "mtg-engine/model"

func cryptbreaker() *model.OracleCard {
	zombies := youControl(model.ObjectFilter{Subtypes: model.ListOf("Zombie")})
	return creatureCard(face("Cryptbreaker", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(1, black), Tap: true, Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.CreateTokens(zombieToken(), 1) }),
			},
			model.ActivatedAbility{
				Cost: model.Cost{TapUntapped: model.NamedCost{N: 3, Filter: &zombies}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					ctx.LoseLife(1, ctx.You())
				}),
			},
		},
	}))
}
