package cards

import "mtg-engine/model"

func trinisphere() *model.OracleCard {
	return model.Permanent(face("Trinisphere", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.TotalCostEffect{
				Spells:  func(v model.View, _ model.AnnouncedCasting) bool { return !v.Object(v.Source()).Tapped },
				Minimum: 3,
			}}}}},
		},
	}))
}
