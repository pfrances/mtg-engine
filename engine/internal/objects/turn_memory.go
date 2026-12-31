package objects

import (
	"slices"

	"mtg-engine/model"
)

// turnMemory is what has happened to an object in the turn under way that the game remembers of it, what its abilities remember aside ([abilityUses]). It goes with the
// object as it changes zones (400.7), stays as its controller changes and is forgotten as the next turn begins ([Table.ForgetTurnMemory]).
type turnMemory struct {
	// tapped is the number of times the permanent became tapped (603.2e), a tapping reversed aside (734.1).
	tapped int
	// damagedBy are the sources that have dealt damage to the permanent (608.2i).
	damagedBy []model.ObjectID // shared with the copies of the table, so replaced rather than written to
}

// ForgetTurnMemory forgets what the objects remember of the turn, as the next one begins.
func (t *Table) ForgetTurnMemory() {
	for i := range t.byID {
		t.byID[i].memory = turnMemory{}
	}
}

// NoteTapped notes that the permanent becomes tapped and reports whether it is the first time it does this turn.
func (t *Table) NoteTapped(id model.ObjectID) (first bool) {
	m := &t.byID[id].memory
	m.tapped++
	return m.tapped == 1
}

// ForgetTapped takes back that the permanent became tapped, as the tapping is reversed (734.1).
func (t *Table) ForgetTapped(id model.ObjectID) { t.byID[id].memory.tapped-- }

// NoteDamaged notes that the source deals damage to the permanent.
func (t *Table) NoteDamaged(id, source model.ObjectID) {
	m := &t.byID[id].memory
	if !slices.Contains(m.damagedBy, source) {
		m.damagedBy = append(slices.Clip(m.damagedBy), source)
	}
}

// WasDamaged reports whether the permanent has been dealt damage during the turn.
func (t *Table) WasDamaged(id model.ObjectID) bool { return len(t.byID[id].memory.damagedBy) != 0 }

// DamagedBy reports whether the source has dealt damage to the permanent during the turn.
func (t *Table) DamagedBy(id, source model.ObjectID) bool {
	return slices.Contains(t.byID[id].memory.damagedBy, source)
}
