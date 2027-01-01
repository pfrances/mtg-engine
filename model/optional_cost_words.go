package model

// OptionalCost is an additional cost the caster may choose to pay as they cast the spell (601.2b), and what paying it allows:
// "You may cast this spell as though it had flash if you pay {2} more to cast it" is {2}, AsThoughFlash (601.3c).
type OptionalCost struct {
	Extra         ManaCost
	AsThoughFlash bool
	// Kind is the keyword whose cost it is, which [OptionalPaid] records as paid for the abilities linked to it (607.2i), but for replicate (702.56b).
	Kind OptionalCostKind
	// AnyNumber is "any number of times": how many is announced as the spell is cast (601.2b), as X is.
	AnyNumber bool
	// Gift is what the chosen opponent is promised, for a gift cost, which asks no mana (702.174a).
	Gift Gift
}

// Kicker returns "Kicker [cost]" (702.33a), an optional cost of the card.
func Kicker(cost ManaCost) OptionalCost {
	return OptionalCost{Extra: cost, Kind: OptionalCostKindKicker}
}

// Multikicker returns "Multikicker [cost]", a kicker cost paid any number of times (702.33c).
func Multikicker(cost ManaCost) OptionalCost {
	return OptionalCost{Extra: cost, Kind: OptionalCostKindKicker, AnyNumber: true}
}

// OptionalCostKind is a keyword that is an optional additional cost.
type OptionalCostKind int

const (
	// OptionalCostKindNone is the kind of a cost of no keyword, of which nothing is recorded.
	OptionalCostKindNone OptionalCostKind = iota
	// OptionalCostKindKicker is kicker (702.33a).
	OptionalCostKindKicker
	// OptionalCostKindSquad is squad (702.157a).
	OptionalCostKindSquad
	// OptionalCostKindReplicate is replicate (702.56a).
	OptionalCostKindReplicate
	// OptionalCostKindGift is gift (702.174a).
	OptionalCostKindGift
)

// OptionalPaid is what the caster of a spell declared they would pay of its optional additional costs, which it and the permanent it becomes keep (400.7d):
// a copy of a permanent, and a permanent that wasn't cast, has none (707.2).
type OptionalPaid struct {
	// Kicked is the number of kicker costs paid: a spell is kicked if it isn't 0 (702.33d).
	Kicked int
	// Squad is the number of times the squad cost was paid (702.157a).
	Squad int
	// Gift is what was promised, [GiftNone] if nothing was (702.174k), and GiftTo the opponent chosen for it, read only then (702.174a).
	Gift   Gift
	GiftTo PlayerID
}

// Pay records that the cost of the kind is paid that many times (601.2b).
func (p *OptionalPaid) Pay(kind OptionalCostKind, times int) {
	switch kind {
	case OptionalCostKindNone, OptionalCostKindReplicate, OptionalCostKindGift: // replicate's payments are kept for each instance of it (702.56b); a gift's with its opponent
	case OptionalCostKindKicker:
		p.Kicked += times // 702.33c, 702.33d
	case OptionalCostKindSquad:
		p.Squad += times // 702.157a
	}
}

// Squad returns the cost of "Squad [cost]" (702.157a), an optional cost of the card paid any number of times; [SquadCopies] is the ability linked to it.
func Squad(cost ManaCost) OptionalCost {
	return OptionalCost{Extra: cost, Kind: OptionalCostKindSquad, AnyNumber: true}
}
