package targeting

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// The targets of an instance of the word "target" with one for each opponent are cards, each owned by a different opponent (601.2c).

// ownedByAnOpponent reports whether the target, a card, is one an opponent of the controller owns.
func ownedByAnOpponent(v model.View, t model.Target) bool {
	return slices.Contains(v.Opponents(), v.Object(t.Object).Owner)
}

// ownedByOneOf reports whether the target has the owner of one of the others, all of them cards, which keep their owner once they are no longer there (108.3).
func ownedByOneOf(v model.View, t model.Target, others []model.Target) bool {
	return slices.ContainsFunc(others, func(o model.Target) bool { return v.Object(o.Object).Owner == v.Object(t.Object).Owner })
}

// oneForEachOwner returns what can be chosen with each candidate's owner, at most one of each being chosen.
func oneForEachOwner(v model.View, t choosing.TargetOptions) choosing.TargetOptions {
	t.Owners = make([]model.PlayerID, len(t.Candidates))
	owners := 0
	for i, c := range t.Candidates {
		t.Owners[i] = v.Object(c.Object).Owner
		if !slices.Contains(t.Owners[:i], t.Owners[i]) {
			owners++
		}
	}
	t.Most = min(t.Most, owners)
	return t
}
