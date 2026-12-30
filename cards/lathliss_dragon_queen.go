package cards

import "mtg-engine/model"

func lathlissDragonQueen() *model.OracleCard {
	return creatureCard(face("Lathliss, Dragon Queen", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(nontoken(youControl(dragon()))))),
				model.Do(func(ctx model.Ctx) { ctx.CreateTokens(dragonToken(5), 1) })).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, red)},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects(ctx.Permanents(youControl(dragon()))),
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
					})
				}),
			},
		},
	}))
}
