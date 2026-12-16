package engine

import "mtg-engine/internal/cardtext"

// Amount is a number a cost uses (107.1), worked out as the cost is paid; its zero value is the number 0.
type Amount = cardtext.Amount

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return cardtext.Fixed(n) }

// ValueOfX returns the value announced for X (107.3a).
func ValueOfX() Amount { return cardtext.ValueOfX() }
