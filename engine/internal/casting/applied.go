package casting

import (
	"iter"

	"mtg-engine/internal/cardtext"
)

// appliedEffects are the effects of resolutions whose cost effect (601.2f), or [model.AsThoughFlash] (601.3b), applied to a casting, which casting the spell uses up if they are for the next spell only (continuous.Effects.EndAt).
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
