package objects

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// abilityUses are the abilities of a permanent activated in a turn, of those that are activated only once each turn (602.5b). It goes with the object as it changes
// zones (400.7) and stays as its controller changes.
type abilityUses struct {
	turn int
	keys []cardtext.AbilityKey // shared with the copies of the table, so replaced rather than written to
}

// ActivatedIn reports whether the ability of the object, one activated only once each turn, has been activated during the turn (602.5b).
func (t *Table) ActivatedIn(id model.ObjectID, k cardtext.AbilityKey, turn int) bool {
	u := &t.byID[id].uses
	return u.turn == turn && slices.Contains(u.keys, k)
}

// MarkActivated notes that the ability of the object, one activated only once each turn, has been activated during the turn.
func (t *Table) MarkActivated(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	u := &t.byID[id].uses
	if u.turn != turn {
		*u = abilityUses{turn: turn}
	}
	u.keys = append(slices.Clip(u.keys), k)
}
