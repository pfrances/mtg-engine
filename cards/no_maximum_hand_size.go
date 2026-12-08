package cards

import "mtg-engine/model"

// You have no maximum hand size.
// {T}: Add {C}.
func reliquaryTower() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:   "Reliquary Tower",
		Oracle: "You have no maximum hand size.\n{T}: Add {C}.",
		Types:  model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	})
}

// You have no maximum hand size.
// {T}: Add {C}.
func thoughtVessel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thought Vessel", ManaCost: cost(2),
		Oracle: "You have no maximum hand size.\n{T}: Add {C}.",
		Types:  model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	})
}

// Flying
// You have no maximum hand size.
// Whenever a creature token you control deals combat damage to a player, draw a card.
func curiosityCrafter() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Curiosity Crafter", ManaCost: cost(3, model.ColorBlue),
		Oracle: "Flying\nYou have no maximum hand size.\nWhenever a creature token you control deals combat damage to a player, draw a card.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bird", "Wizard"),
		Keywords: model.NewKeywordSet(model.KeywordFlying), Power: 3, Toughness: 3,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{}}}}},
			model.Whenever(model.DealCombatDamage(model.A(token(creatureYouControl())), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(3),
		},
	})
}
