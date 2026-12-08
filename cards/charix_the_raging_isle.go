package cards

import (
	"slices"

	"mtg-engine/model"
)

// Spells your opponents cast that target Charix, the Raging Isle cost {2} more to cast.
// {3}: Charix gets +X/-X until end of turn, where X is the number of Islands you control. (Left out.)
func charixTheRagingIsle() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Charix, the Raging Isle", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 2}, Generic: 2},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Leviathan", "Crab"), Power: 0, Toughness: 17,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(2, func(v model.View, c model.Casting) bool {
				return yourOpponentCasts(v, c) && slices.ContainsFunc(c.Targets, func(t model.Target) bool { return t.Object == v.Source() })
			})}}}},
		},
	})
}
