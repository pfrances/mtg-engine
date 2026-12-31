package cards

import "mtg-engine/model"

func leylineTyrant() *model.OracleCard {
	return creatureCard(face("Leyline Tyrant", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.KeepUnspentMana{Players: model.You(), Color: model.ColorRed}}}}},
			model.Whenever(model.Dies(model.This()), payAnyAmountOfRed()).Paragraph(3),
		},
	}))
}

// payAnyAmountOfRed is "You may pay any amount of {R}. When you do, it deals that much damage to any target." (603.12).
func payAnyAmountOfRed() model.Effect {
	return model.ReflexiveThat(func(trigger func(model.Ctx, int)) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			if n, paid := ctx.MayPayAnyAmount(ctx.You(), model.ColorRed); paid {
				trigger(ctx, n)
			}
		})
	}, "when you pay any amount of {R}", func(n int) model.Effect {
		return model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), n, targets...) })
	})
}
