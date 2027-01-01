package cards

import "mtg-engine/model"

func damoclesBaseSwordOfKang() *model.OracleCard {
	return model.Permanent(face("Damocles Base, Sword of Kang", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				return model.Do(func(ctx model.Ctx) {
					villainy := ctx.ChooseOption(player, model.Purpose{},
						"They sacrifice a nontoken creature of their choice", "They lose 2 life and you draw two cards")
					if villainy == 0 {
						ctx.SacrificeChosen(1, nontoken(creature()), player)
						return
					}
					ctx.LoseLife(2, player)
					ctx.Draw(2, ctx.You())
				})
			}).Paragraph(2),
			model.Crew(3),
		},
	}))
}
