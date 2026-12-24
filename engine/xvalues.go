package engine

import (
	"slices"

	"mtg-engine/model"
)

// The X solver: the rules about casting say the mana values they cover as data ([model.Numbers]), which a spell with X has for some values of X
// and not others; it finds those values (601.3a). It reads nothing of the game.

// xValues is the values of X a spell may be cast with, as the rules about casting in force allow them (601.3a): "X must be even", "X can only be 0".
// The zero xValues is every value.
// They are what those rules allow of every natural number (107.3a), not what the player can pay, which [Game.CastOptions] lists ([Options].X).
type xValues struct {
	excluded []bool  // whether x is out, for x below len(excluded)
	tail     [2]bool // whether x is out from len(excluded) on: tail[0] for len(excluded), len(excluded)+2..., tail[1] for the others
}

// Has reports whether X may be x.
func (xs xValues) Has(x int) bool {
	if x < len(xs.excluded) {
		return !xs.excluded[x]
	}
	return !xs.tail[(x-len(xs.excluded))%2]
}

// None reports whether no value of X is allowed.
func (xs xValues) None() bool {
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
func (xs xValues) Min() int {
	for x := range len(xs.excluded) + 2 {
		if xs.Has(x) {
			return x
		}
	}
	return 0
}

// solveX returns the values of X that allowed accepts, given that past bound whether it does depends only on the parity of X.
func solveX(allowed func(x int) bool, bound int) xValues {
	n := max(bound+1, 0)
	xs := xValues{excluded: make([]bool, n), tail: [2]bool{!allowed(n), !allowed(n + 1)}}
	for x := range n {
		xs.excluded[x] = !allowed(x)
	}
	for l := len(xs.excluded); l > 0 && xs.excluded[l-1] == xs.tail[1]; l-- { // the shortest head that says the same
		xs.excluded, xs.tail = xs.excluded[:l-1], [2]bool{xs.tail[1], xs.tail[0]}
	}
	return xs
}

// onlyX returns the set of the one value x.
func onlyX(x int) xValues {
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
func (s spellX) allowed(permit *model.Numbers, forbids []*model.Numbers) xValues {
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
