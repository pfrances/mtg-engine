package cards

import "mtg-engine/model"

func archnemesis() *model.OracleCard {
	return model.Permanent(face("Archnemesis", model.CopiableValues{
		EnchantPlayer: model.EnchantOpponent(),
		Abilities: []model.Ability{
			model.WheneverThat(model.PlayerAttacks(model.You(), model.EnchantedPlayer()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				attack, _ := attacks.First()
				player, _ := attack.Attacked.Player()
				return model.Do(func(ctx model.Ctx) {
					ctx.LoseLife(2, player)
					ctx.Draw(1, ctx.You())
					ctx.GainLife(2, ctx.You())
				})
			}).Paragraph(2),
			model.WheneverThat(model.PlayerAttacks(model.APlayer(), model.You()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				attack, _ := attacks.First()
				return model.Do(func(ctx model.Ctx) {
					if ctx.May(ctx.You(), model.Purpose{Action: model.ActionAttach}) {
						ctx.AttachToPlayer(ctx.Source(), attack.Player)
					}
				})
			}).Paragraph(3),
		},
	}))
}
