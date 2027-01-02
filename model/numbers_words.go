package model

// Numbers is a set of natural numbers, as a rule about casting and an [ObjectFilter] name mana values: "mana value 4 or greater", "even mana values" (202.3).
// It is data rather than a function so that the engine can tell which values of X give a spell a mana value in it (601.3a):
// each set is a threshold or a parity, so a few values of X tell it for every one.
// The zero Numbers holds no number, and any mana value is AtLeast(0); but a filter whose [ObjectFilter.ManaValue] is the zero Numbers asks nothing of mana values.
type Numbers struct {
	kind numbersKind
	n    int
}

type numbersKind int

const (
	numbersAtLeast numbersKind = iota + 1
	numbersAtMost
	numbersEqual
	numbersEven
)

// AtLeast is "n or greater".
func AtLeast(n int) Numbers { return Numbers{kind: numbersAtLeast, n: n} }

// AtMost is "n or less".
func AtMost(n int) Numbers { return Numbers{kind: numbersAtMost, n: n} }

// Equal is "equal to n".
func Equal(n int) Numbers { return Numbers{kind: numbersEqual, n: n} }

// Even is "even" (zero is even).
func Even() Numbers { return Numbers{kind: numbersEven} }

// Has reports whether n is in the set.
func (s Numbers) Has(n int) bool {
	switch s.kind {
	case numbersAtLeast:
		return n >= s.n
	case numbersAtMost:
		return n <= s.n
	case numbersEqual:
		return n == s.n
	case numbersEven:
		return n%2 == 0
	}
	return false
}

// Bound returns the number past which whether a number is in the set depends only on its parity.
func (s Numbers) Bound() int { return s.n }
