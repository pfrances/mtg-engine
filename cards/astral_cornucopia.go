package cards

import "mtg-engine/model"

func astralCornucopia() *model.OracleCard {
	const enters = "This artifact enters with X charge counters on it."
	return model.Permanent(face("Astral Cornucopia", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithXCounters(enters, model.CounterKindCharge),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: countersOnSource(model.CounterKindCharge)},
		},
	}))
}

// countersOnSource returns "for each [kind] counter on [this permanent]" (122.1).
func countersOnSource(kind model.CounterKind) func(model.View) int {
	return func(v model.View) int { return v.Object(v.Source()).Counters.Of(kind) }
}
