package pricing

import "mtg-engine/internal/cardtext"

// XValues is the values of X a spell may be cast with, as the rules about casting in force allow them (601.3a): "X must be even", "X can only be 0".
// The zero XValues is every value.
// They are what those rules allow of every natural number (107.3a), not what the player can pay, which engine's Options.X lists.
type XValues struct {
	excluded []bool  // whether x is out, for x below len(excluded)
	tail     [2]bool // whether x is out from len(excluded) on: tail[0] for len(excluded), len(excluded)+2..., tail[1] for the others
}

// SolveX returns the values of X that allowed accepts, given that past bound whether it does depends only on the parity of X.
func SolveX(allowed func(x int) bool, bound int) XValues {
	n := max(bound+1, 0)
	xs := XValues{excluded: make([]bool, n), tail: [2]bool{!allowed(n), !allowed(n + 1)}}
	for x := range n {
		xs.excluded[x] = !allowed(x)
	}
	for l := len(xs.excluded); l > 0 && xs.excluded[l-1] == xs.tail[1]; l-- { // the shortest head that says the same
		xs.excluded, xs.tail = xs.excluded[:l-1], [2]bool{xs.tail[1], xs.tail[0]}
	}
	return xs
}

// OnlyX returns the set of the one value x.
func OnlyX(x int) XValues {
	return SolveX(func(y int) bool { return y == x }, x)
}

// Has reports whether X may be x.
func (xs XValues) Has(x int) bool {
	if x < len(xs.excluded) {
		return !xs.excluded[x]
	}
	return !xs.tail[(x-len(xs.excluded))%2]
}

// None reports whether no value of X is allowed.
func (xs XValues) None() bool {
	if !xs.tail[0] || !xs.tail[1] {
		return false
	}
	for _, out := range xs.excluded {
		if !out {
			return false
		}
	}
	return true
}

// Min returns the least value of X allowed, or 0 if none is.
func (xs XValues) Min() int {
	for x := range len(xs.excluded) + 2 {
		if xs.Has(x) {
			return x
		}
	}
	return 0
}

// The values of X a player can pay (601.2b, 601.2g-h). Whether one can be paid is not monotone in X, as a greater value may
// make a spell one a cost reduction covers (Krosan Drover), so every value up to a ceiling is tried.

// XCeiling returns a value of X no smaller than any the player could pay of the cost: what the most mana they could pay with and the reductions pay of its {X},
// or, for a cost that has only X life (107.3a), the life they can pay (119.4).
func XCeiling(cost cardtext.Cost, mana, reductions, life int) int {
	if cost.Mana.X > 0 {
		return (mana + reductions) / cost.Mana.X
	}
	return max(life, 0) // 119.4b: 0 life can always be paid
}

// PayableValues returns, ascending, the values of X from 0 to ceiling that are among allowed and that payable accepts.
func PayableValues(allowed XValues, ceiling int, payable func(x int) bool) []int {
	var values []int
	for x := range ceiling + 1 {
		if allowed.Has(x) && payable(x) {
			values = append(values, x)
		}
	}
	return values
}
