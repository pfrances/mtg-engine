package engine

import (
	"iter"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
)

// appliedEffects are the effects of resolutions whose cost effect applied to a casting (601.2f), which casting the spell uses up if they are for the next spell only (continuous.Effects.EndAt).
// It is a value, the first four in an array and a slice past that, as pricing.Changes is: a caller that lists or costs and doesn't cast allocates nothing.
type appliedEffects struct {
	first [4]cardtext.EffectID
	n     int
	more  []cardtext.EffectID
}

// add gathers the effect.
func (a *appliedEffects) add(e cardtext.EffectID) {
	if a.n < len(a.first) {
		a.first[a.n] = e
		a.n++
		return
	}
	a.more = append(a.more, e)
}

// ids returns the effects in the order added.
func (a *appliedEffects) ids() iter.Seq[cardtext.EffectID] {
	return func(yield func(cardtext.EffectID) bool) {
		for _, e := range a.first[:a.n] {
			if !yield(e) {
				return
			}
		}
		for _, e := range a.more {
			if !yield(e) {
				return
			}
		}
	}
}

// ErrIllegalX is returned when a player announces a negative value for X (107.3a), which can't be paid (107.1b),
// or a value other than 0 for a spell or ability without X in its cost (107.3).
var ErrIllegalX = rules.ErrIllegalX
