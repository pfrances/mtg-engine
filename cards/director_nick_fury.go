package cards

import "mtg-engine/model"

func directorNickFury() *model.OracleCard {
	return creatureCard(face("Director Nick Fury", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(youCastSpellOf(subtypeHero)))}}}},
			model.Whenever(model.PlayerAttacks(model.You()), model.Do(func(ctx model.Ctx) {
				revealFromTheTop(ctx, 4, hero(), onTheBottomInARandomOrder())
			})).Paragraph(2),
		},
	}))
}
