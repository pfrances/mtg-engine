package cards

import "mtg-engine/model"

// plusOneCountersOnYourCreatures is "If one or more +1/+1 counters would be put on a creature you control, [what modify gives] instead.", as text says.
func plusOneCountersOnYourCreatures(text string, modify func(model.Replacing, model.ProposedCounters) model.ProposedCounters) model.Ability {
	return model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedCounters]{
		Text: text,
		Applies: func(v model.View, e model.ProposedCounters) bool {
			return e.Object != 0 && e.Counters.Of(model.CounterKindPlusOnePlusOne) > 0 && creatureYouControl().Matches(v, v.Object(e.Object))
		},
		Modify: modify,
	}}}}}
}

// twiceThePlusOnes returns the counters put with twice the +1/+1 counters: "twice that many +1/+1 counters".
func twiceThePlusOnes(_ model.Replacing, e model.ProposedCounters) model.ProposedCounters {
	e.Counters = e.Counters.With(model.CounterKindPlusOnePlusOne, 2*e.Counters.Of(model.CounterKindPlusOnePlusOne))
	return e
}
