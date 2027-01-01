package model

import (
	"cmp"
	"errors"
)

// Cost is a cost (118.1): a mana cost, life to pay, and objects to tap, sacrifice, return to hand, discard or choose. A card writes what it costs besides, or instead of, its mana cost
// (118.8, 118.9), an activated ability's activation cost (602.1a), or a cost an effect asks for as it resolves (118.12a); its zero value is {0}, a cost paid by doing nothing (118.5).
// The engine's reads show a total cost too (601.2f, engine.Action.Cost, engine.Game.CastCost): the mana cost, or the alternative one, with every other cost and change.
// X isn't replaced by the value announced for it there: Mana.X and XLife say the cost has it ([Cost.HasX]), and Mana.Generic may then be below 0,
// as a reduction may take off what X adds. It has no function of the game in it, so that the engine can read what a spell needs, and list what a player can cast,
// before a spell is on the stack. Its filters are the card's: a reader doesn't modify them.
type Cost struct {
	// Mana is the mana in the cost, such as {4}; X is the value its payer announces (107.3a).
	Mana ManaCost
	Life int // "pay N life" (119.4); [Cost.LifeFor] adds X life
	// XLife is how many times the cost says "pay X life" (107.3a, 119.4), X being the value announced, one for all of them (107.3i); 0 for a cost without it.
	// Life is paid besides, as when an alternative cost of N life is added to it (118.9, 601.2f).
	XLife int
	// Choose is "choose a [filter]" among the permanents and the cards in exile: nothing is paid, but what the spell does may use the one chosen, [View.Paid].
	Choose *ObjectFilter

	// SacrificeN is "Sacrifice N [filter]" (701.21a): the permanents the payer names as they activate the ability or cast the spell, which are sacrificed as they pay (601.2h, 602.2b).
	// "Sacrifice a [filter]", as a spell's additional cost says (118.8), has N 1. [View.Paid] is those sacrificed as it resolves. Its zero value is none.
	// The permanent whose ability it is isn't one of them if the cost has SacrificeSelf too: it is sacrificed once.
	SacrificeN NamedCost
	// Return is "Return N [filter] you control to their owner's hand" (118.3, 400.3): the permanents the payer names as they activate the ability or cast the spell, tapped ones too,
	// which are returned as they pay (601.2h, 602.2b). [View.Paid] is those returned as it resolves. Its zero value is none.
	// The permanent whose ability it is may be one of them, unless the cost has SacrificeSelf too: nothing leaves twice.
	Return NamedCost
	// Discard is "discard N [filter] cards" (701.9a): the cards of their hand the payer names as they activate the ability or cast the spell, which are discarded as they
	// pay (601.2h, 602.2b). The card being cast, or whose ability it is, isn't one of them. [View.Paid] is those discarded as it resolves. Its zero value is none.
	Discard NamedCost

	// TapUntapped is "tap N untapped [filter] you control" (118.3): N permanents its controller controls that match and are untapped, which they name as they activate the ability or cast the spell
	// and which are tapped as they pay (601.2h, 602.2b). Their summoning sickness doesn't matter (302.6), and [View.Paid] is them as it resolves. Its zero value is none.
	// The permanent whose ability it is isn't one of them if the cost has Tap too: that one is tapped for {T} (107.5).
	TapUntapped NamedCost

	// The rest are parts the cost of a spell can't have: those of the permanent or card whose ability it is, which only an activated ability's cost has (602.1b), and,
	// a limit of the engine rather than a rule, those that tap permanents or remove counters from among them, or count the life to pay.

	// Tap is {T} (107.5): tapping the permanent whose ability it is.
	Tap bool
	// SacrificeSelf is "Sacrifice [this permanent]" (701.21a).
	SacrificeSelf bool
	// DiscardSelf is "Discard this card" (701.9a), which only a card in a hand can pay: an activated ability with it functions there alone (113.6j).
	DiscardSelf bool
	// Cycling marks the cost as that of a cycling ability: discarding the card to pay it is cycling it (702.29c, 702.29f).
	Cycling bool
	// ExileFromGraveyard is "Exile this card from your graveyard" (701.13a), which only a card in a graveyard can pay: an activated ability with it functions there alone
	// (113.6j, 113.6m).
	ExileFromGraveyard bool
	// LifePerCommanderColor is "Pay life equal to the number of colors in your commanders' color identity" (119.4, 903.4). The engine counts it into Life as it determines the total cost
	// (601.2f, 602.2b). For a player without a commander that number is undefined (903.4f): the total cost still has it, and can't be paid.
	LifePerCommanderColor bool
	// TapPower is "tap any number of untapped [filter] you control with total power N or greater" (702.122a), which crew costs: the permanents its controller names as they activate
	// the ability, tapped as they pay, as those of TapUntapped. Its zero value is none.
	TapPower PowerCost
	// RemoveCounters is "Remove N [kind] counters from [this]" (118.3): the counters its controller removes from the permanent whose ability it is.
	RemoveCounters CounterCost
	// PutCounters is "Put N [kind] counters on [this]": the counters its controller puts on the permanent whose ability it is, as a replacement effect may change (122.6, 606.4), and it can't be paid if a rule in force lets none be put (614.17b).
	PutCounters CounterCost
	// RemoveCountersAmong is "Remove N [kind] counters from among [filter]" (118.3): the counters its controller names as they activate the ability, from the permanents
	// that match, which are removed as they pay (602.2b). Its zero value is none.
	RemoveCountersAmong CountersAmongCost
}

// HasX reports whether the cost has X in it, whose value its payer announces (107.3a): {X} in its mana, or X life to pay.
func (c Cost) HasX() bool { return c.Mana.X > 0 || c.XLife > 0 }

// LegalX reports whether x is a value that can be announced for X in the cost (107.3a): not negative (107.1b), and 0 for a cost without X (107.3).
func (c Cost) LegalX(x int) bool { return x >= 0 && (x == 0 || c.HasX()) }

// LifeFor returns the life the cost has its payer pay with the value x announced for X (107.3a, 119.4), but for what it has still to count ([Cost.LifePerCommanderColor]).
func (c Cost) LifeFor(x int) int {
	return c.Life + c.XLife*x
}

// CountersAmongCost is a number of counters to remove as a cost from among the permanents that match a filter; its zero value is none.
type CountersAmongCost struct {
	// N is how many counters to remove, from among the permanents.
	N int
	// Kind is the kind the counters are of; its zero value is any kind, so the counters named may be of several.
	Kind CounterKind
	// Filter is what the permanents match, seen from the permanent whose ability it is, for its controller: "other artifacts and creatures you control" is Another, Controller and Types.
	Filter *ObjectFilter
}

// Plus returns the cost of a spell whose caster pays both, its mana cost or alternative cost and an additional one (118.8, 118.9d, 601.2f): every part of each.
// It returns an error for costs the engine can't have a spell pay together: one has a part the engine pays for an activated ability alone,
// or both have objects to name, as what is named for a cost is one list (601.2b).
func (c Cost) Plus(d Cost) (Cost, error) {
	for _, part := range [...]Cost{c, d} {
		if part.actsAsAnAbility() {
			return Cost{}, errors.New("a cost of a spell that discards the card, or taps, sacrifices or puts counters on or removes them from the permanent whose ability it would be," +
				" or that removes counters from among permanents, taps them for their total power or counts the life to pay, which the engine doesn't have a spell pay (#158)") // 602.1b, 118.8
		}
		if err := part.checkNamed(); err != nil {
			return Cost{}, err
		}
	}
	if c.partsToName() > 0 && d.partsToName() > 0 {
		return Cost{}, errors.New("two costs of a spell that each have objects to name (#158)") // 601.2b, 601.2f
	}
	sum := c
	sum.Mana = c.Mana.Plus(d.Mana)
	sum.Life += d.Life
	sum.XLife += d.XLife // X is one value for both (107.3i)
	sum.Choose = cmp.Or(c.Choose, d.Choose)
	sum.SacrificeN = cmp.Or(c.SacrificeN, d.SacrificeN)
	sum.Return = cmp.Or(c.Return, d.Return)
	sum.Discard = cmp.Or(c.Discard, d.Discard)
	sum.TapUntapped = cmp.Or(c.TapUntapped, d.TapUntapped)
	return sum, nil
}

// actsAsAnAbility reports whether the cost has a part the engine has an activated ability alone pay: it discards or exiles from a graveyard the card whose ability it is, or taps,
// sacrifices, or puts counters on or removes them from the permanent whose ability it is (602.1b); or, a limit of the engine, it taps permanents, removes counters from among them
// or counts the life to pay in a way the engine has no spell pay.
func (c Cost) actsAsAnAbility() bool {
	return c.DiscardSelf || c.ExileFromGraveyard || c.actsOnItsPermanent() || c.RemoveCountersAmong.N != 0 || c.TapPower.Least != 0 || c.LifePerCommanderColor
}

// actsOnItsPermanent reports whether the cost acts on the permanent whose ability it is: it taps or sacrifices it, or puts counters on it or removes them from it.
func (c Cost) actsOnItsPermanent() bool {
	return c.Tap || c.SacrificeSelf || c.RemoveCounters.N != 0 || c.PutCounters.N != 0
}

// checkNamed returns why the engine can't play what the cost has the player name (601.2b, 602.2b), if it can't: it reads one list of it, so a cost has one part to name at most.
func (c Cost) checkNamed() error {
	for _, n := range [...]NamedCost{c.TapUntapped, c.SacrificeN, c.Return, c.Discard} {
		if n.N < 0 || n.N > 0 && n.Filter == nil {
			return errors.New("a cost that taps, sacrifices, returns or discards a number of objects without saying which")
		}
	}
	if c.TapPower.Least < 0 || c.TapPower.Least > 0 && c.TapPower.Filter == nil {
		return errors.New("a cost that taps permanents for their power without saying which, or how much")
	}
	if c.partsToName() > 1 {
		return errors.New("a cost with two parts to name, of those that tap, sacrifice, return, discard or choose an object (#158)")
	}
	return nil
}

// partsToName returns how many parts of the cost have its payer name objects.
func (c Cost) partsToName() int {
	parts := 0
	for _, named := range [...]bool{
		c.TapPower.Least > 0,
		c.TapUntapped.N > 0,
		c.SacrificeN.N > 0,
		c.Return.N > 0,
		c.Discard.N > 0,
		c.Choose != nil,
	} {
		if named {
			parts++
		}
	}
	return parts
}

// NamedCost is what a cost has its payer name before they pay it (601.2b, 602.2b): a number of objects that match a filter. Its zero value is none.
type NamedCost struct {
	N      int
	Filter *ObjectFilter // seen from the object whose cost it is, for its controller: "Treasures" is any Treasure they control
}

// PowerCost is what a cost has its payer tap for their power: any number of objects that match a filter, their total power Least or greater (702.122a).
// Its zero value is none.
type PowerCost struct {
	Least  int
	Filter *ObjectFilter // seen from the object whose cost it is, for its controller
}

// CounterCost is a number of counters of a kind to remove as a cost; its zero value is none.
type CounterCost struct {
	Kind CounterKind
	N    int
}

// CastFunc is what a card does to its own cost as it is cast (601.2f): given the casting, which holds what the caster chose (the form and the zone it is cast
// from, X, the modes, the targets: "This spell costs {3} less to cast if it targets a tapped creature"), and the cost it starts from, its mana cost or an
// alternative cost, it returns the cost. The engine then adds the additional costs and what the rules in force add and take (601.2f).
// The generic mana may come out below 0: the engine floors it at {0}, once everything is counted (601.2f).
// What it takes off doesn't depend on the value of X, though it may read the casting: the engine lists the values of X a player can pay on that assumption.
type CastFunc func(v View, c AnnouncedCasting, cost Cost) Cost

// CostsLessIf is the [CastFunc] of "This spell costs {n} less to cast if [condition]": the cost less {n} when the condition holds (118.7).
func CostsLessIf(n int, when func(v View, c AnnouncedCasting) bool) CastFunc {
	return func(v View, c AnnouncedCasting, cost Cost) Cost {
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
// TODO(#457): a hybrid symbol of the cost isn't reduced: the reduction takes generic mana, though the half announced first may be of its type (601.2b, 601.2f).
// Generic mana may go below 0: the engine floors the total at {0} once all the changes are applied (601.2f), so that the order reductions without a floor and increases come in doesn't matter for generic mana.
func (c Cost) Less(m ManaCost) Cost {
	c.Mana.Generic -= m.Generic
	for color, n := range m.Symbols {
		reduced := min(n, c.Mana.Symbols[color])
		c.Mana.Symbols[color] -= reduced
		c.Mana.Generic -= n - reduced
	}
	return c
}

// CostFilter says which castings a cost effect covers (601.2f), seen from the effect's source, whose controller its "you" is. Unlike a [CastFilter],
// which decides whether a spell may be cast at all (601.3), before anything is chosen, it applies once the caster has chosen X, the modes, the targets and
// the alternative and additional costs (601.2b-d): it sees the whole spell, X chosen, and may read Casting.Modes and Casting.Targets.
type CostFilter func(v View, c AnnouncedCasting) bool

// CostFilterOf returns the filter of a cost effect that covers the castings f covers: "creature spells you cast" asks nothing a choice changes.
// There is no way back, as a filter of the cost may read X.
func CostFilterOf(f CastFilter) CostFilter {
	return func(v View, c AnnouncedCasting) bool { return f(v, c.Casting) }
}

// SpellCostEffect is the effect of a static ability that changes what spells cost (601.2f, 611.3): "Noncreature spells cost {1} more to cast."
// A resolution creates one too: "The next spell you cast this turn costs {1} less to cast" (611.2f, with [Next]).
// Spells says which castings, seen from the effect's source: it reads the spell as it would be on the stack, in the form it is cast in (601.3e),
// the zone it is cast from, not the card where it sits, and what was chosen for it (X, modes, targets): "Spells your opponents cast that target
// this creature cost {2} more to cast." What it does to the cost is its [CostChange].
type SpellCostEffect struct {
	CostChange

	Spells CostFilter
	// ForEach, if set, makes CostChange what the effect does for each of what it counts as the cost is determined, seen from the effect's source:
	// undaunted is {1} less for each of [Opponents] (702.125a-b).
	ForEach func(View) int
}

// Change returns what the effect does to a cost as seen from its source.
func (e SpellCostEffect) Change(v View) CostChange {
	change := e.CostChange
	if e.ForEach != nil {
		change.Generic *= e.ForEach(v)
	}
	return change
}

// Opponents counts the opponents "you" has, a player who has left not counted (102.2, 800.4a).
func Opponents(v View) int { return len(v.Opponents()) }

// CostChange is what a cost effect does to a cost (601.2f): Generic is the generic mana it adds, negative to reduce; a reduction reduces generic mana only (118.7a).
// LeastMana is "This effect can't reduce the mana in that cost to less than [N] mana" (Training Grounds): the mana value of the cost, colored mana and X counted,
// can't go below it through this reduction; 0 for none. Only a reduction has one.
type CostChange struct {
	Generic   int
	LeastMana int
}

// check returns why the change can't change a cost, if it can't: it changes no generic mana, a least mana is a limit of a reduction only, and it can't be negative.
func (c CostChange) check() error {
	switch {
	case c.Generic == 0:
		return errors.New("a change to a cost that changes no generic mana") // 601.2f, 118.7a
	case c.LeastMana < 0:
		return errors.New("a change to a cost with a negative least mana") // 118.7
	case c.LeastMana > 0 && c.Generic >= 0:
		return errors.New("a change to a cost with a least mana that doesn't reduce it") // 118.7
	}
	return nil
}
