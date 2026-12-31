package paying

// The search for a way to pay a cost where a mana ability asks mana, which other mana abilities have to add first (601.2g-h, 605.3a).

import (
	"cmp"
	"iter"
	"slices"

	"mtg-engine/model"
)

// chainedSources is how many of the sources that ask mana the search tells apart, one bit each: it activates the ways that ask mana of no more.
const chainedSources = 64

// chain is what the search of [canPayChaining] doesn't change: the cost, the sources, those that ask mana first and those alike next to each other, and the limit.
type chain struct {
	cost    model.ManaCost
	sources []manaSource
	twin    []bool // of each source, whether it is alike the one before it
	asking  int    // how many of the first sources ask mana
	limit   tapLimit
	most    int // of each type, more mana than this is never spent

	failed map[chainState]bool // from which the mana can't be paid
	tapped []model.ObjectID    // those activated, for the limit
	paid   int                 // the times the mana was paid
}

// chainState is where the search stands.
type chainState struct {
	next   int    // the source whose ways asking nothing are tried next; the number of sources once those asking mana are
	least  int    // the first of its options it may be activated with, as one alike it before it was
	used   uint64 // the sources that ask mana activated, one bit each
	pool   funds  // the mana there is, what no way asking mana may be paid with apart, in reserved ([markReserved])
	allows allowance
}

// canPayChaining is [canPayWith] where a way of activating a source asks mana: whether some activations of the sources, each once at most and one after another, each paid from the mana
// there is by then, leave mana that pays the cost. No source pays what it asks itself, as its mana isn't there yet (601.2h).
//
// The ways that ask nothing come first, as any order that pays stays one with them first; then those that ask mana, in any order. Sources alike are activated first ones first.
func canPayChaining(pool model.Mana, cost model.ManaCost, allows allowance, sources []manaSource, limit tapLimit) bool {
	asking := slices.Clone(sources)
	slices.SortStableFunc(asking, func(a, b manaSource) int { return cmp.Compare(boolToInt(b.asksMana()), boolToInt(a.asksMana())) })
	c := &chain{cost: cost, limit: limit, failed: map[chainState]bool{}, most: cost.ManaValue()}
	grouping := limit
	if grouping.stays == nil {
		grouping.alike = func(model.ObjectID, model.ObjectID) bool { return true }
	}
	c.sources, c.twin = grouping.grouped(asking)
	available := amount(pool) // no activations net more than this
	for _, s := range c.sources {
		asked, net := 0, 0
		for _, o := range s.options {
			asked = max(asked, o.asks.ManaValue())
			net = max(net, amount(o.mana)-o.asks.ManaValue())
		}
		c.most += asked
		available += net
		if s.asksMana() {
			c.asking = min(c.asking+1, chainedSources)
		}
	}
	return available >= cost.ManaValue() && c.pays(chainState{pool: c.capped(funds{open: pool}), allows: allows})
}

// pays reports whether the mana can be paid from where the search stands.
func (c *chain) pays(at chainState) bool {
	if unpaid(unpaid(c.cost, at.pool.reserved), at.pool.open) == (model.ManaCost{}) {
		c.paid++
		return c.limit.stays == nil || c.limit.stays(c.tapped)
	}
	if c.failed[at] {
		return false
	}
	before := c.paid
	var found bool
	if at.next < len(c.sources) {
		found = c.activateFree(at)
	} else {
		found = c.activateAsking(at)
	}
	if !found && c.paid == before { // the mana was never paid, so the limit, which reads which sources are tapped, played no part
		c.failed[at] = true
	}
	return found
}

// activateFree goes on from the ways that ask nothing of the source next, or from leaving them. With a limit, leaving comes first, so that the set it finds taps what it has to.
func (c *chain) activateFree(at chainState) bool {
	i := at.next
	s := c.sources[i]
	var bit uint64
	if i < c.asking {
		bit = 1 << i
	}
	if c.limit.stays != nil && c.leave(at) {
		return true
	}
	taken := false
	for j := at.least; j < len(s.options); j++ {
		o := s.options[j]
		left, within := at.allows.take(o)
		if o.asksMana() || !within {
			continue
		}
		taken = true
		next := chainState{next: i + 1, used: at.used | bit, pool: c.capped(at.pool.with(o)), allows: left}
		if c.isTwin(i + 1) {
			next.least = j
		}
		if c.activate(s.id, next) {
			return true
		}
	}
	// With no limit, leaving out a source that asks nothing and may ask nothing never helps, as mana added never makes a cost harder to pay.
	return c.limit.stays == nil && (!taken || s.costly() || slices.ContainsFunc(s.options, at.allows.bounds)) && c.leave(at)
}

// leave goes on without the ways that ask nothing of the source next, nor of those alike it.
func (c *chain) leave(at chainState) bool {
	next := at.next + 1
	for c.isTwin(next) {
		next++
	}
	return c.pays(chainState{next: next, used: at.used, pool: at.pool, allows: at.allows})
}

// activateAsking goes on from each way that asks mana of the sources not yet activated, paid each way the pool can.
func (c *chain) activateAsking(at chainState) bool {
	for i, s := range c.sources[:c.asking] {
		bit := uint64(1) << i
		if at.used&bit != 0 || c.isTwin(i) && at.used&(bit>>1) == 0 {
			continue
		}
		for _, o := range s.options {
			after, within := at.allows.take(o)
			if !o.asksMana() || !within {
				continue
			}
			if anyPaying(at.pool.open, at.pool.open, o.asks, func(left model.Mana) bool {
				paid := funds{open: left, reserved: at.pool.reserved}
				return c.activate(s.id, chainState{next: at.next, used: at.used | bit, pool: c.capped(paid.with(o)), allows: after})
			}) {
				return true
			}
		}
	}
	return false
}

// activate goes on from the state the activation of the source leads to.
func (c *chain) activate(id model.ObjectID, next chainState) bool {
	c.tapped = append(c.tapped, id)
	found := c.pays(next)
	c.tapped = c.tapped[:len(c.tapped)-1]
	return found
}

func (c *chain) isTwin(i int) bool { return i < len(c.twin) && c.twin[i] }

// capped returns the pool without the mana of a type no activation or cost could spend, so that states that differ by it only are one.
func (c *chain) capped(pool funds) funds {
	for color := range pool.open {
		pool.open[color] = min(pool.open[color], c.most)
		pool.reserved[color] = min(pool.reserved[color], c.most)
	}
	return pool
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// anyPaying reports whether accepts holds of the pool once what is asked is paid from it, for one of the ways of choosing that mana among what is payable:
// the halves of its hybrid symbols (107.4e) and the mana of its generic part (106.6, 601.2h).
func anyPaying(pool, payable model.Mana, asks model.ManaCost, accepts func(model.Mana) bool) bool {
	if asks.Hybrid == (model.HybridMana{}) { // one way, without the iterator over them
		return anyPayingHalved(pool, payable, asks, accepts)
	}
	for way := range halved(asks) {
		if anyPayingHalved(pool, payable, way, accepts) {
			return true
		}
	}
	return false
}

// anyPayingHalved is [anyPaying] of a cost without hybrid mana symbols.
func anyPayingHalved(pool, payable model.Mana, asks model.ManaCost, accepts func(model.Mana) bool) bool {
	for color, n := range asks.Symbols {
		if min(pool[color], payable[color]) < n {
			return false
		}
		pool[color] -= n
		payable[color] -= n
	}
	return anyPayingGeneric(pool, payable, asks.Generic, accepts)
}

// anyPayingGeneric is [anyPaying] of generic mana alone.
func anyPayingGeneric(pool, payable model.Mana, generic int, accepts func(model.Mana) bool) bool {
	if generic == 0 {
		return accepts(pool)
	}
	for color, n := range pool {
		if n == 0 || payable[color] == 0 {
			continue
		}
		paid, left := pool, payable
		paid[color]--
		left[color]--
		if anyPayingGeneric(paid, left, generic-1, accepts) {
			return true
		}
	}
	return false
}

// halved yields the cost with each of its hybrid mana symbols a colored one of one of its halves (107.4e), each way of them; a cost without any is itself.
func halved(cost model.ManaCost) iter.Seq[model.ManaCost] {
	return func(yield func(model.ManaCost) bool) {
		var from func(c model.ManaCost) bool
		from = func(c model.ManaCost) bool {
			for symbol, n := range c.Hybrid {
				if n == 0 {
					continue
				}
				c.Hybrid[symbol]--
				for _, color := range model.HybridSymbol(symbol).Halves() {
					half := c
					half.Symbols[color]++
					if !from(half) {
						return false
					}
				}
				return true
			}
			return yield(c)
		}
		from(cost)
	}
}

// bringsCloser reports whether the pool after is closer than the pool before to paying what a mana ability asks, alone or with the cost besides: the one sees mana turned into
// a color it asks, the other mana it asks that the cost needs too.
func bringsCloser(cost, asks model.ManaCost, before, after model.Mana) bool {
	lacking := func(cost model.ManaCost, pool model.Mana) int {
		least := -1
		for way := range halved(asks) {
			if n := shortfall(cost.Plus(way), pool); least < 0 || n < least {
				least = n
			}
		}
		return least
	}
	return lacking(model.ManaCost{}, after) < lacking(model.ManaCost{}, before) || lacking(cost, after) < lacking(cost, before)
}
