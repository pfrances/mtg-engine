package casting

import (
	"slices"

	"mtg-engine/engine/internal/pricing"
	"mtg-engine/model"
)

// How the rules about casting see a spell's X: they say the mana values they cover as data ([model.Numbers]), which a spell with X has for some
// values of X and not others (601.3a). It reads nothing of the game.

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
func (s spellX) allowed(permit *model.Numbers, forbids []*model.Numbers) pricing.XValues {
	bound := 0 // past the greatest threshold, whether a set has the mana value depends only on the parity of X
	for _, n := range append([]*model.Numbers{permit}, forbids...) {
		if n != nil {
			bound = max(bound, n.Bound())
		}
	}
	return pricing.SolveX(func(x int) bool {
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
