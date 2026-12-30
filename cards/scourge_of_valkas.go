package cards

import "mtg-engine/model"

func scourgeOfValkas() *model.OracleCard {
	dragons := func(v model.View, _ model.ObjectID) int { return len(v.Permanents(youControl(dragon()))) }
	return creatureCard(face("Scourge of Valkas", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(thisOr(youControl(dragon())))), itDealsDamageToAnyTarget(dragons)).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, red)},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects([]model.ObjectID{ctx.Source()}),
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
					})
				}),
			},
		},
	}))
}
