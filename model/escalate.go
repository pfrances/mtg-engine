package model

import "errors"

// checkEscalate returns why the escalate cost of the face isn't one the engine can ask, if it isn't: it is paid for the modes beyond the first of a spell
// that may have several chosen (702.120a), and each payment is counted as that of a cost paid any number of times.
func (v *CopiableValues) checkEscalate() error {
	if v.Escalate == (ManaCost{}) {
		return nil
	}
	spell, _ := v.Spell()
	if a := spell.announcement; !a.Modal || a.most.isFixed(1) {
		return errors.New("escalate without a choice of several modes") // 702.120a
	}
	if !repeatableCost(v.Escalate) {
		return errors.New("an escalate cost that has X or a hybrid symbol, or asks no mana (#719)")
	}
	return nil
}
