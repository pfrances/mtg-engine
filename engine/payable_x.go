package engine

import "mtg-engine/model"

// The values of X a player can pay (601.2b, 601.2g-h). Whether one can be paid is not monotone in X, as a greater value may
// make a spell one a cost reduction covers (Krosan Drover), so every value up to a ceiling is tried.

// xCeiling returns a value of X no smaller than any the player could pay of the cost: what the most mana they could pay with and the reductions pay of its {X},
// or, for a cost that has only X life (107.3a), the life they can pay (119.4).
func xCeiling(cost Cost, mana, reductions, life int) int {
	if cost.Mana.X > 0 {
		return (mana + reductions) / cost.Mana.X
	}
	return max(life, 0) // 119.4b: 0 life can always be paid
}

// reducedBy returns the generic mana the change takes off a cost (118.7).
func reducedBy(change model.CostChange) int { return max(-change.Generic, 0) }

// payableValues returns, ascending, the values of X from 0 to ceiling that are among allowed and that payable accepts.
func payableValues(allowed xValues, ceiling int, payable func(x int) bool) []int {
	var values []int
	for x := range ceiling + 1 {
		if allowed.Has(x) && payable(x) {
			values = append(values, x)
		}
	}
	return values
}
