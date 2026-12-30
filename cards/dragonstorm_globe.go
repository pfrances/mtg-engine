package cards

import "mtg-engine/model"

func dragonstormGlobe() *model.OracleCard {
	return model.Permanent(face("Dragonstorm Globe", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Each Dragon you control enters with an additional +1/+1 counter on it.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && m.Controller == v.You() && dragon().Matches(v, v.Object(m.Object))
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Counters = m.Counters.With(model.CounterKindPlusOnePlusOne, m.Counters.Of(model.CounterKindPlusOnePlusOne)+1)
					return m
				},
			}}}}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
