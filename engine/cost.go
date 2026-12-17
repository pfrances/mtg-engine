package engine

import (
	"cmp"
	"iter"
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// costEffects gathers the cost changes in force that cover a spell or an ability, and applies them in the order 601.2f and 613.11 give: every increase,
// then every reduction, then the floor at {0}. The order among reductions is the player's (601.2f); the engine applies those with a floor first,
// the higher floor first, each capped by the generic mana the cost has and by its floor, then those without: the lowest total the player can reach.
// It is a value on the caller's stack: an array and a count, with a slice only past four reductions with a floor, which no card makes;
// so no test reaches the slice, nor the order among reductions with a floor, which every card in print with one gives the same floor of one mana.
type costEffects struct {
	more, less int // the increases, and the reductions without a floor
	floored    [4]model.CostChange
	n          int
	spill      []model.CostChange
}

// add gathers the change.
func (c *costEffects) add(ch model.CostChange) {
	switch {
	case ch.Generic >= 0:
		c.more += ch.Generic
	case ch.LeastMana == 0:
		c.less -= ch.Generic
	case c.n < len(c.floored):
		c.floored[c.n] = ch
		c.n++
	default:
		c.spill = append(c.spill, ch)
	}
}

// none reports whether no change was gathered.
func (c *costEffects) none() bool { return c.more == 0 && c.less == 0 && c.n == 0 }

// countingX returns the mana with the value x announced for its {X} counted as generic mana, which is what the cost effects reduce and raise (107.3, 601.2f).
// The cost keeps its {X} for the payment, which counts it back, so [leavingX] takes the generic mana out again, and may leave it below 0.
func countingX(mana model.ManaCost, x int) model.ManaCost {
	mana.Generic += mana.X * x
	return mana
}

// leavingX is [countingX] undone.
func leavingX(mana model.ManaCost, x int) model.ManaCost {
	mana.Generic -= mana.X * x
	return mana
}

// apply returns the cost with the changes applied, the one place a cost is floored at {0}, in this order: every increase; each reduction with a floor, the higher floor first, which takes the generic mana it says,
// but not more than the cost has, and not so much as to leave the cost with less mana than its floor (118.7a); every other reduction, which may take the generic mana below 0
// as [model.Cost.Less] does; then the floor at {0} (601.2f).
// Floored reductions first, for a cost of {3} with a reduction of {2} and Training Grounds leaves {1} then {0}, where the other way leaves {1} that Training Grounds can't reduce;
// the higher floor first, for a cost of {4} with two reductions of {2} that leave at least one and three leaves {3} then {1}, where the lower floor first leaves {2} that the other can't reduce.
// The cap by the generic mana present keeps {R} under Training Grounds at {R}, as its ruling says, and not at −2, which would absorb an increase.
func (c *costEffects) apply(mana model.ManaCost) model.ManaCost {
	mana.Generic += c.more
	floored := c.floored[:c.n]
	if len(c.spill) > 0 {
		floored = slices.Concat(floored, c.spill)
	}
	slices.SortStableFunc(floored, func(a, b model.CostChange) int { return cmp.Compare(b.LeastMana, a.LeastMana) })
	for _, ch := range floored {
		mana.Generic -= max(min(-ch.Generic, mana.Generic, mana.ManaValue()-ch.LeastMana), 0)
	}
	mana.Generic -= c.less
	mana.Generic = max(mana.Generic, 0)
	return mana
}

// appliedEffects are the effects of resolutions whose cost effect applied to a casting (601.2f), which casting the spell uses up if they are for the next spell only ([continuousEffects.endAt]).
// It is a value, the first four in an array and a slice past that, as [costEffects] is: a caller that lists or costs and doesn't cast allocates nothing.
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

// legalX reports whether x is a value that can be announced for X in the cost (107.3a): not negative (107.1b), and 0 for a cost without X (107.3).
func legalX(c Cost, x int) bool { return x >= 0 && (x == 0 || c.HasX()) }
