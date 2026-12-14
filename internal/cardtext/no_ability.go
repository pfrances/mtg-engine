package cardtext

import "mtg-engine/model"

// NoAbility is what a triggered ability that isn't an ability of its source is on the stack, a reflexive (603.12) or a delayed (603.7) one, whose triggering is all of it;
// and what a spell without a spell ability or an enchant ability targets as it is cast: nothing.
type NoAbility struct{}

// Announcement returns what the triggering chooses as it is put on the stack (603.3c-d), and nothing for a spell.
func (NoAbility) Announcement(t *model.Triggering) model.Announcement {
	if t != nil {
		return t.Effect().Announcement()
	}
	return model.NotModal()
}

// Effect returns nothing: a triggered ability's effect is its triggering's.
func (NoAbility) Effect() *model.Effect { return nil }
