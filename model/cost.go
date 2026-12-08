package model

// Cost is what a card says it costs besides, or instead of, its mana cost (118.8, 118.9): a mana cost, life to pay, and an object to sacrifice or choose.
// It has no function of the game in it, so that the engine can read what a spell needs, and list what a player can cast, before a spell is on the stack.
type Cost struct {
	Mana ManaCost
	Life int // "pay N life" (119.4)
	// XLife is "pay X life" (107.3a, 119.4), X being the value announced as the spell is cast; Life is then 0.
	XLife bool
	// Sacrifice is "sacrifice a [filter]" (701.21a): one permanent its caster controls that matches. The caster names it as they announce the spell and it is sacrificed as they pay (601.2h).
	Sacrifice *ObjectFilter
	// Choose is "choose a [filter]" among the permanents and the cards in exile: nothing is paid, but what the spell does may use the one chosen, [View.Paid].
	Choose *ObjectFilter

	// The rest are the costs of an activated ability only (602.1b), which the cost of a spell can't have.

	// Tap is {T} (107.5): tapping the permanent whose ability it is.
	Tap bool
	// SacrificeSelf is "Sacrifice [this permanent]" (701.21a).
	SacrificeSelf bool
	// TapUntapped is "tap an untapped [filter] you control" (118.3): one permanent its controller controls that matches and is untapped, which they name as they activate the ability
	// and which is tapped as they pay (602.2b). The permanent's summoning sickness doesn't matter (302.6), and [View.Paid] is it as it resolves.
	TapUntapped *ObjectFilter
	// RemoveCounters is "Remove N [kind] counters from [this]" (118.3): the counters its controller removes from the permanent whose ability it is.
	RemoveCounters CounterCost
	// PutCounters is "Put N [kind] counters on [this]": the counters its controller puts on the permanent whose ability it is, as a replacement effect may change (122.6, 606.4).
	PutCounters CounterCost
	// SacrificeN is "Sacrifice N [filter]" (701.21a): the permanents its controller names as they activate the ability, which are sacrificed as they pay (602.2b).
	// [View.Paid] is those sacrificed as the ability resolves. Its zero value is none; [Cost.Sacrifice] is the one permanent a spell's additional cost sacrifices.
	SacrificeN SacrificeCost
	// RemoveCountersAmong is "Remove N counters from among [filter]" (118.3): the counters, of any kinds, its controller names as they activate the ability, from the permanents
	// that match, which are removed as they pay (602.2b). Its zero value is none.
	RemoveCountersAmong CountersAmongCost
}

// CountersAmongCost is a number of counters to remove as a cost from among the permanents that match a filter; its zero value is none.
type CountersAmongCost struct {
	// N is how many counters to remove, of any kinds, from among the permanents.
	N int
	// Filter is what the permanents match, seen from the permanent whose ability it is, for its controller: "other artifacts and creatures you control" is Another, Controller and Types.
	Filter *ObjectFilter
}

// actsOnItsPermanent reports whether the cost is one only an activated ability can have (602.1b): it taps, sacrifices, or puts counters on or removes them from the permanent whose ability it is,
// or from among permanents.
func (c Cost) actsOnItsPermanent() bool {
	return c.Tap || c.SacrificeSelf || c.TapUntapped != nil || c.RemoveCounters.N != 0 || c.PutCounters.N != 0 || c.RemoveCountersAmong.N != 0
}

// SacrificeCost is a number of permanents that match a filter to sacrifice as a cost; its zero value is none.
type SacrificeCost struct {
	N      int
	Filter *ObjectFilter // seen from the permanent whose ability it is, for its controller: "Treasures" is any Treasure they control
}

// CounterCost is a number of counters of a kind to remove as a cost; its zero value is none.
type CounterCost struct {
	Kind CounterKind
	N    int
}

// PROTOTYPE (explore/cast-func): the engine knows whether a card can be cast and applies what the game does to its cost;
// the card only says what it does to its own cost, through Cast.
//
//   - Whether it can be cast: from the hand by default (601.2a), from another zone if a permission says so (CastRules).
//   - The cost it starts from: its mana cost, or an alternative cost a permission gives, such as Warp(cost), or the card has (118.9), which the caster picks (601.2b).
//   - Cast: what the card does to that cost ("This spell costs {2} less to cast if ..."); nil leaves it as it is.
//   - Then the engine adds the additional cost, the continuous effects of the game (Thalia), and floors the total at {0} (601.2f, Cost.Total).

// WarpCost names the alternative cost of warp (702.185a).
const WarpCost = "warp"

// WithoutPayingManaCost names the alternative cost of casting a spell without paying its mana cost (118.9, 601.2f): {0}, to which additional costs
// and cost increases still apply. Omniscience gives it, and a resolving spell or ability that has a card cast ([Ctx.MayCastWithoutPaying]): cascade, discover.
const WithoutPayingManaCost = "without paying its mana cost"

// AlternativeCost is a cost a spell may be cast for rather than its mana cost (118.9): one a card has, through any permission, as it names no zone
// (evoke, dash, overload), or the one a permission gives ([CastPermission].Instead).
// Name is what a caster chooses it by, never "", which is the mana cost; Of is the cost, which may depend on the spell as it would be on the stack:
// Bolas's Citadel's life equal to its mana value. The zero AlternativeCost is none.
type AlternativeCost struct {
	Name string
	Of   func(spell Object) Cost
	// Becomes is what the spell cast for it becomes as it is put on the stack (601.2a, 611.2f): the modifications of an effect the rules apply to it alone, which lasts
	// as long as the rule says, and the permanent the spell becomes keeps (400.7a), as bestow's Aura (702.103b); nil for none. Each has a [Fixed] value, if it has one.
	Becomes []Mod
}

// Alternative returns the alternative cost of that name which is the same cost for every spell.
func Alternative(name string, cost Cost) AlternativeCost {
	return AlternativeCost{Name: name, Of: func(Object) Cost { return cost }}
}

// Warp returns "Warp [cost]" (702.185a): "You may cast this card from your hand by paying [cost] rather than its mana cost", a permission of the card's own,
// whose cost another permission can name ("using its warp ability"); the engine exiles the permanent at the next end step.
func Warp(cost Cost) CastPermission {
	return CastPermission{From: ZoneHand, Spells: AnySpell, Instead: Alternative(WarpCost, cost)}
}

// CastFunc is what a card does to its own cost as it is cast (601.2f): given the casting, which holds what the caster chose (the form and the zone it is cast
// from, X, the modes, the targets: "This spell costs {3} less to cast if it targets a tapped creature"), and the cost it starts from, its mana cost or an
// alternative cost, it returns the cost. The generic mana may come out below 0: Cost.Total floors it, once everything is counted.
type CastFunc func(v View, c Casting, cost Cost) Cost

// CostsLessIf is the [CastFunc] of "This spell costs {n} less to cast if [condition]": the cost less {n} when the condition holds (118.7).
func CostsLessIf(n int, when func(v View, c Casting) bool) CastFunc {
	return func(v View, c Casting, cost Cost) Cost {
		if when(v, c) {
			return cost.Less(Generic(n))
		}
		return cost
	}
}

// CostLess is the static ability "Spells that [filter] cost {n} less to cast" (118.7, 601.2f).
func CostLess(n int, spells CostFilter) SpellCostEffect {
	return SpellCostEffect{Spells: spells, Generic: -n}
}

// CostMore is the static ability "Spells that [filter] cost {n} more to cast" (118.7, 601.2f).
func CostMore(n int, spells CostFilter) SpellCostEffect {
	return SpellCostEffect{Spells: spells, Generic: n}
}

// Generic returns {n}: n generic mana, what "costs {n} less" or "{n} more" names.
func Generic(n int) ManaCost { return ManaCost{Generic: n} }

// More returns the cost increased by the mana (601.2f).
func (c Cost) More(m ManaCost) Cost {
	c.Mana = c.Mana.Plus(m)
	return c
}

// Less returns the cost reduced by the mana (601.2f, 118.7). Generic mana reduces only generic mana (118.7a). A colored or colorless symbol
// reduces mana of its type, and what it can't reduces generic mana instead (118.7b-d): "{W}{B} less" on {1}{W} is {0}.
// Generic mana may go below 0 until Total floors it, so that the order reductions and increases come in doesn't matter for generic mana.
func (c Cost) Less(m ManaCost) Cost {
	c.Mana.Generic -= m.Generic
	for color, n := range m.Symbols {
		reduced := min(n, c.Mana.Symbols[color])
		c.Mana.Symbols[color] -= reduced
		c.Mana.Generic -= n - reduced
	}
	return c
}

// Total returns the cost as it is paid: generic mana below 0 counts as 0 (601.2f).
func (c Cost) Total() Cost {
	c.Mana.Generic = max(c.Mana.Generic, 0)
	return c
}

// CostFilter says which castings a cost effect covers (601.2f), seen from the effect's source, whose controller its "you" is. Unlike a [CastFilter],
// which decides whether a spell may be cast at all (601.3), before anything is chosen, it applies once the caster has chosen X, the modes, the targets and
// the alternative and additional costs (601.2b-d): it may read Casting.Spell.X, Casting.Modes and Casting.Targets.
// The two types are distinct so that a filter of one stage isn't taken for the other: only a CastFilter is checked blind to X ([OracleCard.Check]).
type CostFilter func(v View, c Casting) bool

// SpellCostEffect is a static ability of a permanent that changes what spells cost (601.2f, 611.3): "Noncreature spells cost {1} more to cast."
// Spells says which castings, seen from the permanent's side: it reads the spell as it would be on the stack, in the form it is cast in (601.3e),
// the zone it is cast from, not the card where it sits, and what was chosen for it (X, modes, targets): "Spells your opponents cast that target
// this creature cost {2} more to cast." Generic is what it adds (negative to reduce).
type SpellCostEffect struct {
	Spells  CostFilter
	Generic int
}
