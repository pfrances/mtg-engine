package model

import "errors"

// checkEscalate returns why the escalate cost of the face isn't one the engine can ask, if it isn't: it is paid for the modes beyond the first of a spell
// that may have several chosen (702.120a), and each payment is counted as that of a cost paid any number of times.
func (v *CopiableValues) checkEscalate() error {
	e := v.Escalate
	if e == (Cost{}) {
		return nil
	}
	spell, _ := v.Spell()
	if a := spell.announcement; !a.Modal || a.most.isFixed(1) {
		return errors.New("escalate without a choice of several modes") // 702.120a
	}
	if e != (Cost{Mana: e.Mana, TapUntapped: e.TapUntapped}) {
		return errors.New("an escalate cost of anything but mana and permanents to tap (#719)")
	}
	if e.Mana != (ManaCost{}) && !repeatableCost(e.Mana) || e.Mana == (ManaCost{}) && e.TapUntapped.N <= 0 {
		return errors.New("an escalate cost that has X or a hybrid symbol, or asks nothing (#719)")
	}
	return e.checkNamed()
}
