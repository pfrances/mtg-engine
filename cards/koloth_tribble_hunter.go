package cards

import "mtg-engine/model"

func kolothTribbleHunter() *model.OracleCard {
	tribbles := creature()
	tribbles.Subtypes = model.ListOf("Tribble")
	return creatureCard(face("Koloth, Tribble Hunter", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokensForEach(tribbleToken(), 2, ctx.Players()...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: tribbles},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
				Rules:   []model.ScopedRulesMod{{Scope: model.Matching{Filter: tribbles}, Mod: model.Goaded{}}},
			}},
		},
	}))
}
