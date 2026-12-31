package replacement

import (
	"math"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// The player a shield is around, or its permanent's controller, chooses which damage it prevents of what is dealt at once (615.7). The choice is made as the shield applies
// to a damage, of the amounts the damage has then, so that damage an effect applied before the shield has made bigger can have all of the shield, and it binds every damage
// that waits for the shield, so that the shield can't be kept from one of them by being given to it, then to another effect.
//
// Nor can a shield be kept while damage it applies to is dealt by ordering another shield before it on some of the damage only: what it prevents of the damage that waits
// for it is then at least what it isn't sure to be able to use on the rest ([sureLater]), where that can be told.

// unlimited is the most a prevention effect may prevent of an event about which no choice limits it ([Process.Prevent]).
const unlimited = math.MaxInt

// applyShield applies the shield of the effect, by index, to the event. If the shield is still to apply to more damage of the batch than is left of it, the chooser first
// chooses which of it the shield prevents; of one damage alone, there is one way to choose, which no player is asked about. The options are the damage, this one first,
// then the others in the order of the events, each one its source with its amount, and as many are chosen as the shield has left, each option no more times than its amount;
// the damage that waits for the shield gets at least what it can't be sure to use on the rest ([choices.Choice.Among], [sureLater]), and if that leaves one split, no one is asked.
// The shield then prevents what is chosen of this damage and of each other that waits for it. A damage that waits for another effect first is chosen among again
// as the shield applies to it.
func (r *Process[E]) applyShield(w replacingReading, g Asks, batch []Process[E], i int) {
	from := r.Effects[i].From
	options := []choices.Option{r.option()}
	total := options[0].Number
	var others, later []*Process[E] // later are those of others that wait for another effect first
	var bound []int                 // the options of the damage that waits for this shield
	boundTotal := total
	for j := range batch {
		if other := &batch[j]; other.awaits(g, from) { // not r, which no longer waits for it
			o := other.option()
			others, options, total = append(others, other), append(options, o), total+o.Number
			if other.shield == from {
				bound, boundTotal = append(bound, len(options)-1), boundTotal+o.Number
			} else {
				later = append(later, other)
			}
		}
	}
	left := w.ShieldLeft(from)
	if total <= left {
		r.modify(w, g, i, unlimited)
		return
	}
	affected, _ := r.Event.Affected()
	c := choices.Choice{Player: r.chooser, Object: affected, Purpose: model.Purpose{Action: model.ActionPreventDamage}, Options: options, Least: left, Most: left, MoreThanOnce: true}
	// What is left of the shield can't all go to the damage that doesn't wait for it, so only a bound above that rules a split out.
	if least := min(boundTotal, left-sureLater(w, g, from, later)); least > max(0, left-(total-boundTotal)) {
		c.Among, c.LeastAmong = append([]int{0}, bound...), least
	}
	var chosen []int
	if oneSplit(&c) {
		chosen = choosing.Split(&c)
	} else {
		chosen = g.Chosen(c)
	}
	r.modify(w, g, i, choosing.TimesChosen(chosen, 0))
	for k, other := range others {
		// One whose share is none may come once the others' have used the shield up, which then no longer applies (615.3).
		if other.shield == from && w.ShieldLeft(from) > 0 {
			other.shield = 0
			other.modify(w, g, other.among[0], choosing.TimesChosen(chosen, k+1))
			other.next(w, g)
		}
	}
}

// option returns the damage the event would deal as an option of the choice: its source, with its amount.
func (r *Process[E]) option() choices.Option {
	source, amount := r.Damage(r.Event)
	return choices.Option{Kind: choices.OptionKindObject, Object: source, Number: amount}
}

// awaits reports whether the shield of the effect is still to apply to the event: the effect hasn't had its opportunity, or has had it and the event waits for it.
func (r *Process[E]) awaits(g viewing, from cardtext.EffectID) bool {
	i := slices.IndexFunc(r.Effects, func(x Of[E]) bool { return x.From == from })
	return i >= 0 && r.pending(g, i)
}

// pending reports whether the effect, by index, is still to apply to the event: it hasn't had its opportunity, or is the shield the event waits for, and applies.
func (r *Process[E]) pending(g viewing, i int) bool {
	x := &r.Effects[i]
	if r.applied[i] && (x.From == 0 || r.shield != x.From) || !r.happens() {
		return false
	}
	return x.Replacement.Applies(g.ViewEntering(x.Source, x.You, r.entering()), r.Event)
}
