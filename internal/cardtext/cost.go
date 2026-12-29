package cardtext

import (
	"mtg-engine/model"
)

// Cost is a cost (118.1): an activated ability's activation cost (602.1a), everything before the colon, a spell's additional cost (118.8) or total cost (601.2f),
// or a cost an effect asks for as it resolves, "unless [a player] pays" (118.12a); its zero value is {0}, a cost paid by doing nothing (118.5).
// A spell's additional cost "Sacrifice a [filter]" is SacrificeN with N 1, and "Choose a [filter]" is Choose.
// What the cost has its controller name, they name as they activate the ability or cast the spell (601.2b, 602.2b): what to tap (TapUntapped, TapPower), to sacrifice (SacrificeN),
// to discard (Discard), to choose (Choose) or to remove counters from (RemoveCountersAmong).
type Cost struct {
	// Mana is the mana in the cost, such as {4}; X is the value its controller announces (107.3a).
	Mana model.ManaCost
	// Tap reports whether the cost has the tap symbol {T}: tapping the permanent whose ability it is (107.5).
	Tap bool
	// SacrificeSelf reports whether the cost has its controller sacrifice the permanent whose ability it is: "Sacrifice [this]" (701.21a).
	SacrificeSelf bool
	// DiscardSelf reports whether the cost has its controller discard the card whose ability it is: "Discard this card" (701.9a).
	DiscardSelf bool
	// ExileFromGraveyard reports whether the cost has its controller exile the card whose ability it is from their graveyard (701.13a).
	ExileFromGraveyard bool
	// Life is the life the cost has its controller pay (119.4): a fixed number, [Fixed], or X, [ValueOfX], the value they announce (601.2b, 107.3a); engine.Fixed and engine.ValueOfX for a caller of the engine.
	Life Amount
	// TapUntapped is "Tap N untapped [filter] you control" (118.3): the permanents its controller names as they activate the ability, none of which is the one whose ability it is
	// unless the filter allows it and the cost has no {T}, which taps that one already (107.5), and whose summoning sickness doesn't matter (302.6). The zero value is none.
	TapUntapped model.NamedCost
	// TapPower is "Tap any number of untapped [filter] you control with total power N or greater" (702.122a): the permanents its controller names as they activate the ability. The zero value is none.
	TapPower model.PowerCost
	// RemoveCounters is the counters the cost has its controller remove from the permanent whose ability it is: "Remove N [kind] counters from [this]".
	RemoveCounters model.CounterCost
	// PutCounters is the counters the cost has its controller put on the permanent whose ability it is: "Put N [kind] counters on [this]", which the replacement effects of counters put apply to (122.6), and which can't be paid if a rule in force lets none be put (614.17b).
	PutCounters model.CounterCost
	// SacrificeN is "Sacrifice N [filter]" (701.21a): the permanents its controller names as they activate the ability, which are sacrificed as they pay. The zero value is none.
	// The permanent whose ability it is isn't one of them if the cost has SacrificeSelf, which sacrifices it besides.
	SacrificeN model.NamedCost
	// Discard is "Discard N [filter] cards" (701.9a): the cards of their hand its controller names, which are discarded as they pay. The zero value is none.
	Discard model.NamedCost
	// RemoveCountersAmong is "Remove N counters from among [filter]": the counters its controller names as they activate the ability, from the permanents that match.
	RemoveCountersAmong model.CountersAmongCost
	// Choose is, for the additional cost of a spell, "choose a [filter]" (118.8, [model.Cost.Choose]): the one permanent or card in exile its caster names, which isn't sacrificed. nil for none.
	// The spell can be cast only if there is one to choose, and the one named must match; nothing pays it, there being nothing to pay.
	Choose *model.ObjectFilter
}

// costOf returns the cost the engine pays of what a card says it costs (118.1).
func costOf(c model.Cost) Cost {
	cost := Cost{Mana: c.Mana, Tap: c.Tap, SacrificeSelf: c.SacrificeSelf, DiscardSelf: c.DiscardSelf, ExileFromGraveyard: c.ExileFromGraveyard, Life: Fixed(c.Life), TapUntapped: c.TapUntapped, TapPower: c.TapPower, RemoveCounters: c.RemoveCounters, PutCounters: c.PutCounters, SacrificeN: c.SacrificeN, Discard: c.Discard, RemoveCountersAmong: c.RemoveCountersAmong, Choose: c.Choose}
	if c.Sacrifice != nil {
		cost.SacrificeN = model.NamedCost{N: 1, Filter: c.Sacrifice} // a spell's "sacrifice a [filter]" is sacrificed as "Sacrifice N [filter]" is (118.8)
	}
	if c.XLife {
		cost.Life = ValueOfX()
	}
	return cost
}

// HasX reports whether the cost has X in it, whose value its controller announces (107.3a): {X} in its mana, or X life to pay.
func (c Cost) HasX() bool { return c.Mana.X > 0 || c.Life.kind == amountX }

// LegalX reports whether x is a value that can be announced for X in the cost (107.3a): not negative (107.1b), and 0 for a cost without X (107.3).
// It is a function, as a method would join the public API through engine.Cost.
func LegalX(c Cost, x int) bool { return x >= 0 && (x == 0 || c.HasX()) }

// TapsNamed reports whether paying the cost taps what its controller names (118.3).
// It is a function, as [LegalX] is.
func TapsNamed(c Cost) bool {
	return c.TapPower.Least > 0 || c.TapUntapped.N > 0
}

// amountKind is how an [Amount] is worked out.
type amountKind int

const (
	// amountFixed is a number given; it is the zero value, so that the zero Amount is the number 0.
	amountFixed amountKind = iota
	// amountX is the value of X announced for the spell (107.3a).
	amountX
)

// Amount is a number a cost uses (107.1), worked out as the cost is paid; its zero value is the number 0.
type Amount struct {
	kind amountKind
	n    int // a fixed amount's number, or what an X amount has added to it
}

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return Amount{kind: amountFixed, n: n} }

// ValueOfX returns the value announced for X (107.3a).
func ValueOfX() Amount { return Amount{kind: amountX} }

// WithX returns the number the amount is with the value x announced for X (107.3a).
func (a Amount) WithX(x int) int {
	if a.kind == amountX {
		return x + a.n
	}
	return a.n
}

// Plus returns the amount with n added to it: X plus n for an X amount (118.9, 601.2f: the life an alternative cost has paid, on top of X life paid as an additional cost).
func (a Amount) Plus(n int) Amount {
	a.n += n
	return a
}
