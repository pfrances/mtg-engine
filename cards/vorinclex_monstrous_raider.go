package cards

import (
	"slices"

	"mtg-engine/model"
)

// Trample, haste.
// If you would put one or more counters on a permanent or player, put twice that many of each of those kinds of counters on that permanent or player instead.
// If an opponent would put one or more counters on a permanent or player, they put half that many of each of those kinds of counters on that permanent or player instead, rounded down.
func vorinclexMonstrousRaider() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Vorinclex, Monstrous Raider", ManaCost: cost(4, green, green),
		Oracle:     "Trample, haste\nIf you would put one or more counters on a permanent or player, put twice that many of each of those kinds of counters on that permanent or player instead.\nIf an opponent would put one or more counters on a permanent or player, they put half that many of each of those kinds of counters on that permanent or player instead, rounded down.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Praetor"),
		Keywords: keywords(model.KeywordTrample, model.KeywordHaste), Power: 6, Toughness: 6,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.CounterReplacement{
				Text:    "If you would put one or more counters on a permanent or player, put twice that many of each of those kinds of counters on that permanent or player instead.",
				Applies: func(v model.View, e model.ProposedCounters) bool { return e.Putter == v.You() && putsCounters(e) },
				Modify: func(_ model.View, e model.ProposedCounters) model.ProposedCounters {
					return scaleCounters(e, func(n int) int { return n * 2 })
				},
			}}}}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.CounterReplacement{
				Text: "If an opponent would put one or more counters on a permanent or player, they put half that many of each of those kinds of counters on that permanent or player instead, rounded down.",
				Applies: func(v model.View, e model.ProposedCounters) bool {
					return slices.Contains(v.Opponents(), e.Putter) && putsCounters(e)
				},
				Modify: func(_ model.View, e model.ProposedCounters) model.ProposedCounters {
					return scaleCounters(e, func(n int) int { return n / 2 })
				},
			}}}}},
		},
	})
}

// scaleCounters returns the counters put with the number of each kind that scale gives.
func scaleCounters(e model.ProposedCounters, scale func(n int) int) model.ProposedCounters {
	var scaled model.Counters
	for kind, n := range e.Counters.All() {
		scaled = scaled.With(kind, scale(n))
	}
	e.Counters = scaled
	return e
}

// putsCounters reports whether one or more counters would be put.
func putsCounters(e model.ProposedCounters) bool {
	return !e.Counters.IsZero()
}
