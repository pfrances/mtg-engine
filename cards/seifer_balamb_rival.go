package cards

import "mtg-engine/model"

func seiferBalambRival() *model.OracleCard {
	return creatureCard(face("Seifer, Balamb Rival", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.WheneverThat(model.PlayerAttacks(model.You(), model.APlayer()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				attack, _ := attacks.First()
				return model.On(model.TargetPermanent(controlledBy(attack.Defending, creature())),
					func(ctx model.Ctx, targets []model.ObjectID) { ctx.Goad(targets...) })
			}).Paragraph(2),
			model.WheneverThat(
				model.Attacking(model.AnOpponent(), model.BecomesBlockedByAtLeast(model.A(creature()), 2, creature())),
				model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
					block, _ := blocks.First()
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects{block.Attacker}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordDeathtouch)}},
					})
				}),
			).Paragraph(3),
		},
	}))
}
