package cards

import "mtg-engine/model"

func theGuardianOfForever() *model.OracleCard {
	return creatureCard(face("The Guardian of Forever", model.CopiableValues{
		Keywords: keywords(model.KeywordDefender),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(4), SacrificeN: model.NamedCost{N: 1, Filter: new(another(nontoken(creature())))}},
				Effect: model.Do(func(ctx model.Ctx) {
					var sacrificed []model.ObjectID // "that card", which the cost moved (400.7j)
					for _, permanent := range ctx.Paid() {
						if card, found := ctx.Became(permanent); found {
							sacrificed = append(sacrificed, card)
						}
					}
					returnAtNextEndStep(ctx, sacrificed)
				}),
			},
		},
	}))
}
