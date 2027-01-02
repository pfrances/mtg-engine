package objects

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// SourceAbility is an ability of an object, as one on the stack names the one it is.
type SourceAbility struct {
	source model.ObjectID
	key    cardtext.AbilityKey
}

// NewSourceAbility returns the ability k of the object source.
func NewSourceAbility(source model.ObjectID, k cardtext.AbilityKey) SourceAbility {
	return SourceAbility{source, k}
}

// stackedAbility is which ability of its source an ability on the stack is.
type stackedAbility struct {
	id      model.ObjectID
	ability SourceAbility
}

// SetSourceAbility gives the ability on the stack, one that remembers what it did earlier ("Do this only once each turn", 603.2h), which ability of its source it is.
// The table keeps it rather than the object, which every copy of the game would carry for the few that are of such an ability, in a list shared with the copies, so replaced rather than written to.
func (t *Table) SetSourceAbility(id model.ObjectID, a SourceAbility) {
	left := slices.DeleteFunc(slices.Clone(t.stacked), func(s stackedAbility) bool { return t.byID[s.id].CeasedToExist })
	left = append(left, stackedAbility{id, a})
	t.stacked = left
}

// CopyAbilityState gives the copy of an ability on the stack what the original keeps beside its source and choices (707.10): for a triggered ability its triggering,
// and which ability of its source it is, if the original is noted as one (707.10b).
func (t *Table) CopyAbilityState(original, made model.ObjectID) {
	from, to := &t.byID[original], &t.byID[made]
	to.triggering, to.triggeredAt = from.triggering, from.triggeredAt
	if i := slices.IndexFunc(t.stacked, func(s stackedAbility) bool { return s.id == original }); i >= 0 {
		t.SetSourceAbility(made, t.stacked[i].ability)
	}
}

// SourceAbility returns which ability of which object the ability on the stack is, as [Table.SetSourceAbility] gave it.
func (t *Table) SourceAbility(id model.ObjectID) SourceAbility {
	i := slices.IndexFunc(t.stacked, func(s stackedAbility) bool { return s.id == id })
	return t.stacked[i].ability
}
