package cards

import "mtg-engine/model"

func ghoulcallerGisa() *model.OracleCard {
	return creatureCard(face("Ghoulcaller Gisa", model.CopiableValues{
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Mana: cost(0, black), Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: new(another(creature()))}},
			Effect: model.Do(func(ctx model.Ctx) {
				for _, sacrificed := range ctx.Paid() {
					ctx.CreateTokens(zombieToken(), ctx.Object(sacrificed).Power) // as it last existed (608.2h)
				}
			}),
		}},
	}))
}
