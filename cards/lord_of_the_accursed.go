package cards

import "mtg-engine/model"

func lordOfTheAccursed() *model.OracleCard {
	return creatureCard(face("Lord of the Accursed", model.CopiableValues{
		Abilities: []model.Ability{
			getsPlusOnePlusOne(another(youControl(zombie()))),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, black), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects(ctx.Permanents(zombie())),
						Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordMenace)}},
					})
				}),
			},
		},
	}))
}
