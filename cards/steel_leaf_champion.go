package cards

import "mtg-engine/model"

func steelLeafChampion() *model.OracleCard {
	return creatureCard(face("Steel Leaf Champion", model.CopiableValues{Abilities: []model.Ability{cantBeBlockedByPower2OrLess()}}))
}

// cantBeBlockedByPower2OrLess is "This creature can't be blocked by creatures with power 2 or less.".
func cantBeBlockedByPower2OrLess() model.Static {
	small := where(creature(), func(_ model.View, o model.Object) bool { return o.Power <= 2 })
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{By: small}}}}}
}
