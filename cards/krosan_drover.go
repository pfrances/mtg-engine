package cards

import "mtg-engine/model"

func krosanDrover() *model.OracleCard {
	return creatureCard(face("Krosan Drover", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(2, func(v model.View, c model.AnnouncedCasting) bool {
				return c.Player == v.You() && c.Spell.Types.Has(model.CardTypeCreature) && c.Spell.ManaValue() >= 6
			})}}}},
		},
	}))
}
