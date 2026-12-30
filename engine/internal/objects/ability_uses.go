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
	// keys are the uses, those of the abilities and those of the actions of "Do this only once each turn" players have taken (603.2h).
	keys []abilityUse // shared with the copies of the table, so replaced rather than written to
}

// abilityUse is a use of an ability of the object in the turn.
type abilityUse struct {
	key cardtext.AbilityKey
	// taker is 1 plus the player who took the action of the ability; 0 for a use of the ability itself, which no player has one of their own of.
	taker int
}

func takenBy(k cardtext.AbilityKey, p model.PlayerID) abilityUse { return abilityUse{k, int(p) + 1} }

// UsedIn reports whether the ability of the object, one limited to once each turn, has been used during the turn.
func (t *Table) UsedIn(id model.ObjectID, k cardtext.AbilityKey, turn int) bool {
	return t.used(id, abilityUse{key: k}, turn)
}

// MarkUsed notes that the ability of the object, one limited to once each turn, has been used during the turn.
func (t *Table) MarkUsed(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	t.noteUse(id, abilityUse{key: k}, turn)
}

// UnmarkUsed takes back the use of the ability of the object in the turn, as the action that made it is reversed (734.1).
func (t *Table) UnmarkUsed(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	if u := &t.byID[id].uses; u.turn == turn {
		u.keys = slices.DeleteFunc(slices.Clone(u.keys), func(used abilityUse) bool { return used == abilityUse{key: k} })
	}
}

// DoneIn reports whether the player has taken the action of the ability during the turn. An object that has left its zone and come back is another one (400.7),
// whose abilities are others.
func (t *Table) DoneIn(a SourceAbility, p model.PlayerID, turn int) bool {
	return t.used(a.source, takenBy(a.key, p), turn)
}

// MarkDone notes that the player has taken the action of the ability during the turn.
func (t *Table) MarkDone(a SourceAbility, p model.PlayerID, turn int) {
	t.noteUse(a.source, takenBy(a.key, p), turn)
}

func (t *Table) used(id model.ObjectID, use abilityUse, turn int) bool {
	u := &t.byID[id].uses
	return u.turn == turn && slices.Contains(u.keys, use)
}

func (t *Table) noteUse(id model.ObjectID, use abilityUse, turn int) {
	u := &t.byID[id].uses
	if u.turn != turn {
		*u = abilityUses{turn: turn}
	}
	u.keys = append(slices.Clip(u.keys), use)
}
