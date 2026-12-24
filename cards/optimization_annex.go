package cards

import "mtg-engine/model"

func optimizationAnnex() *model.OracleCard {
	return creatureCard(face("Optimization Annex", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedCounters]{
				Text: "If one or more charge counters would be put on an artifact you control, that many plus one charge counters are put on it instead.",
				Applies: func(v model.View, e model.ProposedCounters) bool {
					return e.Object != 0 && e.Counters.Of(model.CounterKindCharge) > 0 && youControl(artifact()).Matches(v, v.Object(e.Object))
				},
				Modify: func(_ model.Replacing, e model.ProposedCounters) model.ProposedCounters {
					e.Counters = e.Counters.With(model.CounterKindCharge, e.Counters.Of(model.CounterKindCharge)+1)
					return e
				},
			}}}}},
		},
	}))
}
