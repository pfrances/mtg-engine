package cards

import "mtg-engine/model"

func reliquaryTower() *model.OracleCard {
	return model.Permanent(face("Reliquary Tower", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	}))
}

func thoughtVessel() *model.OracleCard {
	return model.Permanent(face("Thought Vessel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	}))
}

func curiosityCrafter() *model.OracleCard {
	return model.Permanent(face("Curiosity Crafter", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}},
			model.Whenever(model.DealCombatDamage(model.A(token(creatureYouControl())), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(3),
		},
	}))
}
