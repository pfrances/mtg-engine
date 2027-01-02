package damage

import (
	"slices"

	"mtg-engine/engine/internal/replacement"
	"mtg-engine/model"
)

// additionalEffect is the additional effect of a prevention effect (615.5) for one recipient of the damage dealt at once. The effect takes place once for all the damage
// it applied to that would have been dealt to it, as a prevention effect is applied to simultaneous damage as a whole (615.13).
type additionalEffect struct {
	by        replacement.Of[model.ProposedDamage]
	to        model.Recipient
	prevented int
}

// additionalEffects returns the additional effects of the prevention effects that applied to the damage, in the order of the damage each first applied to.
func additionalEffects(events []replacement.Process[model.ProposedDamage]) []additionalEffect {
	var all []additionalEffect
	for i := range events {
		for _, p := range events[i].Prevented {
			to := p.Before.To
			k := slices.IndexFunc(all, func(x additionalEffect) bool { return x.to == to && x.by.Same(&p.By) })
			if k < 0 {
				k = len(all)
				all = append(all, additionalEffect{by: p.By, to: to})
			}
			all[k].prevented += p.Before.Amount - p.After.Amount
		}
	}
	return all
}

// takePlace has each additional effect take place.
func takePlace(g Asks, additional []additionalEffect) {
	for _, x := range additional {
		x.by.Replacement.Additional()(putting{g: g, you: x.by.You}, x.to, x.prevented)
	}
}

// putting is the [model.AdditionalEffect] of an effect its controller puts counters with.
type putting struct {
	g   Asks
	you model.PlayerID
}

// PutCounters implements [model.AdditionalEffect].
func (p putting) PutCounters(kind model.CounterKind, n int, ids ...model.ObjectID) {
	p.g.PutCountersOnEach(p.you, kind, n, ids)
}
