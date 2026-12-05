package engine

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"mtg-engine/model"
)

// The X solver: the rules about casting say the mana values they cover as data ([model.Numbers]), which a spell with X has for some values of X
// and not others; it finds those values (601.3a). It reads nothing of the game.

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

// spellX is a spell as the rules about casting see its X: its mana value for each value of X (202.3e), and either the value chosen (601.2b),
// or, if the player is still to choose it as they begin to cast the spell, none, and the rules are solved for X (601.3a).
type spellX struct {
	manaValue func(x int) int
	x         int
	choosing  bool
}

// allows reports whether the spell's mana value is in permit, nil for every mana value: with the value of X chosen, or, X still to be chosen, with some value.
func (s spellX) allows(permit *model.Numbers) bool {
	if s.choosing {
		return !s.allowed(permit, nil).None()
	}
	return covers(permit, s.manaValue(s.x))
}

// allowed returns the values of X that give the spell a mana value in permit and in none of forbids, nil for every mana value.
func (s spellX) allowed(permit *model.Numbers, forbids []*model.Numbers) XValues {
	bound := 0 // past the greatest threshold, whether a set has the mana value depends only on the parity of X
	for _, n := range append([]*model.Numbers{permit}, forbids...) {
		if n != nil {
			bound = max(bound, n.Bound())
		}
	}
	return solveX(func(x int) bool {
		mv := s.manaValue(x)
		return covers(permit, mv) && !slices.ContainsFunc(forbids, func(n *model.Numbers) bool { return covers(n, mv) })
	}, bound)
}

// forbiddenBy returns the rules of fs whose mana values, nil for every one, have the spell's with the value of X chosen.
func forbiddenBy[F any](s spellX, fs []F, mv func(F) *model.Numbers) []F {
	return slices.DeleteFunc(slices.Clone(fs), func(f F) bool { return !covers(mv(f), s.manaValue(s.x)) })
}

// covers reports whether the mana values n, nil for every one, have mv.
func covers(n *model.Numbers, mv int) bool { return n == nil || n.Has(mv) }

// leavingNoX returns the rules a refusal to begin to cast a spell names, out of fs, which together leave no value of X (601.3a), as none says:
// each rule that alone leaves none, as with a value chosen (601.2e); if none does, fs without each rule the others left already cover,
// tried from the last.
func leavingNoX[F any](fs []F, leaveNone func([]F) bool) []F {
	var alone []F
	for _, f := range fs {
		if leaveNone([]F{f}) {
			alone = append(alone, f)
		}
	}
	if len(alone) > 0 {
		return alone
	}
	kept := slices.Clone(fs)
	for i := range slices.Backward(fs) {
		if without := slices.Delete(slices.Clone(kept), i, i+1); leaveNone(without) {
			kept = without
		}
	}
	return kept
}
