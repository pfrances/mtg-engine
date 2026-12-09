package cards

import "mtg-engine/model"

// You have no maximum hand size.
// {T}: Add {C}.
func reliquaryTower() *model.OracleCard {
	return model.Permanent(face("Reliquary Tower", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	}))
}

// You have no maximum hand size.
// {T}: Add {C}.
func thoughtVessel() *model.OracleCard {
	return model.Permanent(face("Thought Vessel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	}))
}

// Flying
// You have no maximum hand size.
// Whenever a creature token you control deals combat damage to a player, draw a card.
func curiosityCrafter() *model.OracleCard {
	return model.Permanent(face("Curiosity Crafter", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}},
			model.Whenever(model.DealCombatDamage(model.A(token(creatureYouControl())), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(3),
		},
	}))
}
