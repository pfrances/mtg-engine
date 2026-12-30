package cards

import "mtg-engine/model"

func masterTransmuter() *model.OracleCard {
	return creatureCard(face("Master Transmuter", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, blue), Tap: true, Return: model.NamedCost{N: 1, Filter: new(artifact())}},
				Effect: model.Do(func(ctx model.Ctx) {
					if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), artifact())); ok {
						ctx.PutOntoBattlefield(model.Entering{}, card)
					}
				}),
			},
		},
	}))
}
