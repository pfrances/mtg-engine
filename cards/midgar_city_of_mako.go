package cards

import "mtg-engine/model"

func midgarCityOfMako() *model.OracleCard {
	midgar := landFace("Midgar, City of Mako", model.ColorBlack, model.EntersTapped())
	raid := model.Sorcery(face("Reactor Raid", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				if len(ctx.Permanents(youControl(artifactOrCreature()))) == 0 {
					return // 608.2d: what is impossible can't be chosen
				}
				if ctx.MayPay(ctx.You(), model.Purpose{Action: model.ActionSacrifice}) { // "If you do" (118.12)
					ctx.SacrificeChosen(1, artifactOrCreature(), ctx.You())
					ctx.Draw(2, ctx.You())
				}
			})},
		},
	}))
	return model.Adventurer(midgar, raid)
}
