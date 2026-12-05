package engine

import (
	"fmt"
	"strconv"
	"strings"
)

// XValues is the values of X a spell may be cast with, as the rules about casting in force allow them (601.3a): "X must be even", "X can only be 0".
// The zero XValues is every value.
// PROTOTYPE: X may be any natural number (107.3a); the engine doesn't know what the player can pay.
type XValues struct {
	excluded []bool  // whether x is out, for x below len(excluded)
	tail     [2]bool // whether x is out from len(excluded) on: tail[0] for len(excluded), len(excluded)+2..., tail[1] for the others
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

// Any reports whether every value of X is allowed.
func (xs XValues) Any() bool {
	return len(xs.excluded) == 0 && !xs.tail[0] && !xs.tail[1]
}

// String returns the values, as "even", "0, 1" or "0, 3+".
func (xs XValues) String() string {
	if xs.Any() {
		return "any"
	}
	var parts []string
	for x, out := range xs.excluded {
		if !out {
			parts = append(parts, strconv.Itoa(x))
		}
	}
	from := len(xs.excluded)
	switch {
	case !xs.tail[0] && !xs.tail[1]:
		parts = append(parts, fmt.Sprintf("%d+", from))
	case !xs.tail[0] || !xs.tail[1]:
		first := from
		if xs.tail[0] {
			first++
		}
		parity := map[int]string{0: "even", 1: "odd"}[first%2]
		if first > 1 {
			parity += fmt.Sprintf(" from %d", first)
		}
		parts = append(parts, parity)
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// solveX returns the values of X that allowed accepts, given that past bound whether it does depends only on the parity of X.
func solveX(allowed func(x int) bool, bound int) XValues {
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

// onlyX returns the set of the one value x.
func onlyX(x int) XValues {
	return solveX(func(y int) bool { return y == x }, x)
}
