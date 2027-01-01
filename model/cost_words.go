package model

// CounterCost is a number of counters of a kind to remove as a cost; its zero value is none.
type CounterCost struct {
	Kind CounterKind
	N    int
}

// Generic returns {n}: n generic mana, what "costs {n} less" or "{n} more" names.
func Generic(n int) ManaCost { return ManaCost{Generic: n} }

// CostChange is what a cost effect does to a cost (601.2f): Generic is the generic mana it adds, negative to reduce; a reduction reduces generic mana only (118.7a).
// LeastMana is "This effect can't reduce the mana in that cost to less than [N] mana" (Training Grounds): the mana value of the cost, colored mana and X counted,
// can't go below it through this reduction; 0 for none. Only a reduction has one.
type CostChange struct {
	Generic   int
	LeastMana int
}
