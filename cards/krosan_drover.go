package cards

import "mtg-engine/model"

// Creature spells you cast with mana value 6 or greater cost {2} less to cast.
func krosanDrover() *model.OracleCard {
	return creatureCard(face("Krosan Drover", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(2, func(v model.View, c model.Casting) bool {
				return c.Player == v.You() && c.Spell.Types.Has(model.CardTypeCreature) && c.Spell.ManaValue() >= 6
			})}}}},
		},
	}))
}
