package cards

import "mtg-engine/model"

func korCauseOfVengeance() *model.OracleCard {
	return creatureCard(face("Kor, Cause of Vengeance", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()), model.Do(func(ctx model.Ctx) {
				fodder := another(creatureYouControl())
				if len(ctx.Sacrificeable(fodder)) == 0 {
					return // 608.2d: what is impossible can't be chosen
				}
				if ctx.MayPay(ctx.You(), model.Purpose{Action: model.ActionSacrifice}) { // "If you do" (118.12)
					ctx.SacrificeChosen(1, fodder, ctx.You())
					ctx.Draw(1, ctx.You())
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.Matching{Filter: klingonOrWarrior(youControl(model.ObjectFilter{}))},
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
					})
				}
			})).Paragraph(1),
		},
	}))
}
