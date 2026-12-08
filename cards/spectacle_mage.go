package cards

import "mtg-engine/model"

// Flying
// Instant and sorcery spells you cast with mana value 5 or greater cost {1} less to cast.
func spectacleMage() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Spectacle Mage", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorRed: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bird", "Shaman"), Power: 2, Toughness: 2,
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.Casting) bool {
				return c.Player == v.You() && (c.Spell.Types.Has(model.CardTypeInstant) || c.Spell.Types.Has(model.CardTypeSorcery)) && c.Spell.ManaValue() >= 5 // X counts (202.3e)
			})}}}},
		},
	})
}
