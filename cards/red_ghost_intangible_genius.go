package cards

import "mtg-engine/model"

func redGhostIntangibleGenius() *model.OracleCard {
	return creatureCard(face("Red Ghost, Intangible Genius", model.CopiableValues{
		Abilities: []model.Ability{
			model.Ward(cost(2)).Paragraph(1),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{}}}}},
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(apeVillainToken(), 1) })).Paragraph(3),
		},
	}))
}

// apeVillainToken is "a 3/3 red Ape Villain creature token with haste".
func apeVillainToken() model.Token {
	return model.CreatureToken(3, 3, model.NewColors(model.ColorRed), "Ape", subtypeVillain).With(model.KeywordHaste)
}
