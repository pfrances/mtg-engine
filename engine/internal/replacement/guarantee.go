package replacement

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// sureLater returns how much the shield of the effect is sure to be able to prevent of the damage that waits for another effect before it (615.7), whatever the other
// shields are then given to: what is left of that damage once those that apply to it, and the effects that prevent a part of it (615.10), are used up. What such an
// effect takes is what its Modify takes off the damage, asked here ahead of its application: a prevention effect's Modify has no player choose anything.
// A damage another prevention effect may take whole counts for nothing.
//
// Where that can't be told, it returns [unlimited], which bounds nothing, as a bound could refuse a legal split: while an effect that is no prevention effect is still
// to apply to one of the damage, which may raise it, as a doubling the player applies before the shield; and while the other shields don't apply to the same of the
// damage. A shield can then still be kept while damage it applies to is dealt.
func sureLater[E model.Proposed](w replacingReading, g viewing, from cardtext.EffectID, later []*Process[E]) int {
	var shields []cardtext.EffectID // the other shields that apply to each of it
	total := 0
	for k, r := range later {
		affected, _ := r.Event.Affected()
		event, whole := r.Event, false // event is what the effects that prevent a part of it leave
		var own []cardtext.EffectID    // the other shields that apply to it
		for i, x := range r.Effects {
			if x.From == from || r.ended(w, i) || !r.pending(g, i) {
				continue
			}
			if x.Replacement.Kind != model.ReplacementKindPrevention {
				return unlimited
			}
			switch {
			case w.ShieldLeft(x.From) > 0:
				own = append(own, x.From)
			case x.Replacement.PreventsAll:
				whole = true
			default:
				event = x.Replacement.Modify(g.Replacing(x.Source, x.You, affected, r.entering()), event)
			}
		}
		slices.Sort(own)
		own = slices.Compact(own)
		if k > 0 && !slices.Equal(own, shields) {
			return unlimited
		}
		shields = own
		if !whole {
			_, amount := r.Damage(event)
			total += max(0, amount)
		}
	}
	for _, shield := range shields {
		total -= w.ShieldLeft(shield)
	}
	return max(0, total)
}

// oneSplit reports whether the bound on the choice of a shield ([choices.Choice.LeastAmong]) leaves one way to split it: one amount for the damage it binds, and one
// way to give each side its amount. Without a bound, a shield asked about always has several.
func oneSplit(c *choices.Choice) bool {
	if c.LeastAmong == 0 {
		return false
	}
	bound, rest := 0, 0
	for i, o := range c.Options {
		if slices.Contains(c.Among, i) {
			bound += o.Number
		} else {
			rest += o.Number
		}
	}
	least, most := max(c.LeastAmong, c.Most-rest), min(bound, c.Most)
	return least == most && oneWay(least, bound, len(c.Among)) && oneWay(c.Most-least, rest, len(c.Options)-len(c.Among))
}

// oneWay reports whether there is one way to give the amount to damage of the total that the count of them deal: none of it, all of it, or all to the only one.
func oneWay(amount, total, count int) bool { return amount == 0 || amount == total || count == 1 }
