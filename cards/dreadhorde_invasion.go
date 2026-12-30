package cards

import "mtg-engine/model"

func dreadhordeInvasion() *model.OracleCard {
	return model.Permanent(face("Dreadhorde Invasion", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.You())
				amass(ctx, subtypeZombie, 1)
			})).Paragraph(1),
			model.WheneverThat(model.Attacks(model.A(withPowerAtLeast(token(youControl(zombie())), 6))), gainsLifelink).Paragraph(2),
		},
	}))
}

// gainsLifelink is "it gains lifelink until end of turn", of the creature that attacked.
func gainsLifelink(attacked model.List[model.AttackerDeclared]) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		if attack, ok := attacked.First(); ok {
			ctx.Create(model.UntilEndOfTurn, model.Continuous{
				Objects: model.TheseObjects{attack.Attacker},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}},
			})
		}
	})
}
