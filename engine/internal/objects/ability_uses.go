package objects

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// abilityUses is what the abilities of a permanent have done that they remember: in a turn, those limited to once each turn used, activated (602.5b) or triggered,
// the modes chosen of those that choose one not chosen this turn and the resolutions of those that count them; and from earlier turns too, the modes chosen of those
// that choose one not chosen, which a copy effect that gives the ability again starts afresh, as it gives a new one (113.2c). It goes with the object
// as it changes zones (400.7) and stays as its controller changes.
type abilityUses struct {
	turn int
	// keys are the uses of the turn, in the order they were made.
	keys []abilityUse // shared with the copies of the table, so replaced rather than written to
	// ever are the modes chosen that can't be chosen again, shared as keys is.
	ever []abilityUse
}

// abilityUse is a use of an ability of the object in the turn.
type abilityUse struct {
	key  cardtext.AbilityKey
	what useKind
	n    int // the player of useKindTaken, the mode of useKindModeChosen; 0 for the others
}

func takenBy(k cardtext.AbilityKey, p model.PlayerID) abilityUse {
	return abilityUse{key: k, what: useKindTaken, n: int(p)}
}

func ofAbility(k cardtext.AbilityKey) abilityUse { return abilityUse{key: k, what: useKindOfAbility} }

func modeOf(a SourceAbility, mode int) abilityUse {
	return abilityUse{key: a.key, what: useKindModeChosen, n: mode}
}

type useKind int

const (
	useKindOfAbility  useKind = iota + 1 // of an ability limited to once each turn, which no player has one of their own of
	useKindTaken                         // a player took the action of an ability that reads "Do this only once each turn" (603.2h)
	useKindModeChosen                    // a mode was chosen of an ability that chooses one not chosen before (700.2b)
	useKindResolved                      // an ability that counts its resolutions resolved, noted once for each (608.2c)
)

// UsedIn reports whether the ability of the object, one limited to once each turn, has been used during the turn.
func (t *Table) UsedIn(id model.ObjectID, k cardtext.AbilityKey, turn int) bool {
	return t.used(id, ofAbility(k), turn)
}

// MarkUsed notes that the ability of the object, one limited to once each turn, has been used during the turn.
func (t *Table) MarkUsed(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	t.noteUse(id, ofAbility(k), turn)
}

// UnmarkUsed takes back the use of the ability of the object in the turn, as the action that made it is reversed (734.1).
func (t *Table) UnmarkUsed(id model.ObjectID, k cardtext.AbilityKey, turn int) {
	if u := &t.byID[id].uses; u.turn == turn {
		u.keys = slices.DeleteFunc(slices.Clone(u.keys), func(used abilityUse) bool { return used == ofAbility(k) })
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

// ModeChosen reports whether the mode of the ability has been chosen, as far back as the limit looks: during the turn, or ever.
func (t *Table) ModeChosen(a SourceAbility, mode int, l model.ModeLimit, turn int) bool {
	if l == model.ModeLimitOnce {
		return slices.Contains(t.byID[a.source].uses.ever, modeOf(a, mode))
	}
	return t.used(a.source, modeOf(a, mode), turn)
}

// MarkModeChosen notes that the mode of the ability has been chosen during the turn, for as long as the limit remembers it.
func (t *Table) MarkModeChosen(a SourceAbility, mode int, l model.ModeLimit, turn int) {
	if l == model.ModeLimitOnce {
		u := &t.byID[a.source].uses
		u.ever = append(slices.Clip(u.ever), modeOf(a, mode))
		return
	}
	t.noteUse(a.source, modeOf(a, mode), turn)
}

// NoteResolution notes that the ability resolves and returns how many times it has in the turn, this one included.
func (t *Table) NoteResolution(a SourceAbility, turn int) int {
	use := abilityUse{key: a.key, what: useKindResolved}
	t.noteUse(a.source, use, turn)
	times := 0
	for _, used := range t.byID[a.source].uses.keys {
		if used == use {
			times++
		}
	}
	return times
}

func (t *Table) used(id model.ObjectID, use abilityUse, turn int) bool {
	u := &t.byID[id].uses
	return u.turn == turn && slices.Contains(u.keys, use)
}

func (t *Table) noteUse(id model.ObjectID, use abilityUse, turn int) {
	u := &t.byID[id].uses
	if u.turn != turn {
		*u = abilityUses{turn: turn, ever: u.ever}
	}
	u.keys = append(slices.Clip(u.keys), use)
}
