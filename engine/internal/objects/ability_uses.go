package objects

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// abilityUses are the abilities of a permanent used in a turn, of those that are limited to once each turn: activated (602.5b) or triggered. It goes with the object
// as it changes zones (400.7) and stays as its controller changes.
type abilityUses struct {
	turn int
	keys []cardtext.AbilityKey // shared with the copies of the table, so replaced rather than written to
}

// UsedIn reports whether the ability of the object, one limited to once each turn, has been used during the turn.
func (t *Table) UsedIn(id model.ObjectID, k cardtext.AbilityKey, turn int) bool {
	u := &t.byID[id].uses
	return u.turn == turn && slices.Contains(u.keys, k)
}

// MarkUsed notes that the ability of the object, one limited to once each turn, has been used during the turn.
func (t *Table) MarkUsed(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	u := &t.byID[id].uses
	if u.turn != turn {
		*u = abilityUses{turn: turn}
	}
	u.keys = append(slices.Clip(u.keys), k)
}

// UnmarkUsed takes back the use of the ability of the object in the turn, as the action that made it is reversed (734.1).
func (t *Table) UnmarkUsed(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	if u := &t.byID[id].uses; u.turn == turn {
		u.keys = slices.DeleteFunc(slices.Clone(u.keys), func(used cardtext.AbilityKey) bool { return used == k })
	}
}
