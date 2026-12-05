package model

// Numbers is a set of natural numbers, as a rule about casting names mana values: "mana value 4 or greater", "even mana values" (202.3).
// It is data rather than a function so that the engine can tell which values of X give a spell a mana value in it (601.3a):
// each set is a threshold or a parity, so a few values of X tell it for every one.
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
	numbersOdd
)

// AtLeast is "n or greater".
func AtLeast(n int) Numbers { return Numbers{kind: numbersAtLeast, n: n} }

// AtMost is "n or less".
func AtMost(n int) Numbers { return Numbers{kind: numbersAtMost, n: n} }

// Equal is "equal to n".
func Equal(n int) Numbers { return Numbers{kind: numbersEqual, n: n} }

// Even is "even" (zero is even).
func Even() Numbers { return Numbers{kind: numbersEven} }

// Odd is "odd".
func Odd() Numbers { return Numbers{kind: numbersOdd} }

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
	case numbersOdd:
		return n%2 == 1
	}
	return false
}

// Bound returns the number past which whether a number is in the set depends only on its parity.
func (s Numbers) Bound() int { return s.n }
