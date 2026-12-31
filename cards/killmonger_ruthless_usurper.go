package cards

import "mtg-engine/model"

func killmongerRuthlessUsurper() *model.OracleCard {
	return creatureCard(face("Killmonger, Ruthless Usurper", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				defender, ok := ctx.DefendingPlayer(ctx.Source())
				if !ok {
					return
				}
				n := len(ctx.Permanents(controlledBy(defender, artifact())))
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: n})}}})
			})).Paragraph(2),
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if damage, ok := dealt.First(); ok {
						if p, isPlayer := damage.To.Player(); isPlayer {
							ctx.SacrificeChosen(1, artifact(), p)
						}
					}
					ctx.CreateTokens(model.TreasureToken(), 1)
				})
			}).Paragraph(3),
		},
	}))
}
