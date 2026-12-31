package cards

import "mtg-engine/model"

func humanTorch() *model.OracleCard {
	wubrg := cost(0, model.ColorRed, model.ColorGreen, model.ColorWhite, model.ColorBlue)
	// The damage is dealt by the Human Torch: it is the source of the ability that watches, "he".
	burnTheOthers := model.WheneverThat(model.DealCombatDamage(model.This(), model.AnOpponent()), func(dealt model.List[model.CombatDamage]) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			damage, ok := dealt.First()
			if !ok {
				return
			}
			var others []model.PlayerID
			for _, p := range ctx.Opponents() {
				if !damage.To.Is(p) {
					others = append(others, p)
				}
			}
			ctx.Damage(ctx.Source(), damage.Amount, model.RecipientPlayers(others...)...)
		})
	})
	return creatureCard(face("Human Torch", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{
					model.AddKeywords{Keywords: keywords(model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordHaste)},
				}})
			})).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), wubrg) {
					ctx.CreateDelayedTriggerThisTurn(burnTheOthers)
				}
			})).Paragraph(2),
		},
	}))
}
