package cards

import (
	"slices"

	"mtg-engine/model"
)

// Spells your opponents cast that target Charix, the Raging Isle cost {2} more to cast.
// {3}: Charix gets +X/-X until end of turn, where X is the number of Islands you control.
func charixTheRagingIsle() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Charix, the Raging Isle", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(2, func(v model.View, c model.Casting) bool {
				return yourOpponentCasts(v, c) && slices.ContainsFunc(c.Targets, func(t model.Target) bool { return t.Object == v.Source() })
			})}}}},
		},
	})), "its activated ability \"{3}: Charix gets +X/-X until end of turn, where X is the number of Islands you control\"")
}
