package model

import "errors"

// doneOnce is "Do this only once each turn" (603.2h), after an instruction its player may follow.
type doneOnce struct {
	purpose Purpose
	can     func(View) bool // whether the action can be taken
}

// MayOnceEachTurn returns the effect of a triggered ability as one its controller may have or not, "You may [effect]. Do this only once each turn." (603.2h),
// with what they are asked. Once they have taken the action in a turn, the ability doesn't trigger again for them, and one of it already on the stack offers nothing.
// Declining takes no action, nor does resolving while can, given the game as the ability sees it, reports that the action can't be taken: they aren't asked.
// can must report false whenever a "yes" would do nothing, as that "yes" would otherwise use up the turn's.
func (e Effect) MayOnceEachTurn(purpose Purpose, can func(View) bool) Effect {
	switch {
	case can == nil:
		return e.failing(errors.New("an action done once each turn without what tells whether it can be taken"))
	case e.once != nil:
		return e.failing(errors.New("an effect limited to once each turn twice"))
	}
	e.once = &doneOnce{purpose, can}
	return e
}

// DoneOnceEachTurn returns what the player of an effect that reads "Do this only once each turn" is asked, and whether the action can be taken; ok is false for another effect.
func (e Effect) DoneOnceEachTurn() (purpose Purpose, can func(View) bool, ok bool) {
	if e.once == nil {
		return Purpose{}, nil, false
	}
	return e.once.purpose, e.once.can, true
}

// IsDoneOnceEachTurn reports whether the ability reads "Do this only once each turn" (603.2h).
func (a TriggeredAbility) IsDoneOnceEachTurn() bool { return a.sample.once != nil }
