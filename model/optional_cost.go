package model

import "errors"

// checkOptionalCosts returns why the optional costs the face has aren't ones the engine can play, if they aren't: what is paid any number of times is recorded
// by keyword, so one cost at most is (702.157b), one the engine can count ([repeatableCost]).
// A gift cost names a gift and no other cost does (702.174a), and one cost at most is a gift, which one record keeps.
func (v *CopiableValues) checkOptionalCosts() error {
	repeatable, gifts := 0, 0
	for _, o := range v.OptionalCosts {
		if (o.Kind == OptionalCostKindGift) != (o.Gift != GiftNone) {
			return errors.New("a gift cost without a gift, or a gift that is no gift cost") // 702.174a
		}
		if o.Gift != GiftNone {
			gifts++
		}
		if !o.AnyNumber {
			continue
		}
		repeatable++
		if o.AsThoughFlash {
			return errors.New("a cost paid any number of times that allows something")
		}
		if !repeatableCost(o.Extra) {
			return errors.New("a cost paid any number of times that has X or a hybrid symbol, or asks no mana (#719)")
		}
	}
	if gifts > 1 {
		return errors.New("two gifts, which the record of what was promised can't tell apart (#719)")
	}
	if repeatable > 1 {
		return errors.New("two costs paid any number of times, which the record of what was paid can't tell apart (#719)") // 702.157b
	}
	return nil
}

// repeatableCost reports whether the engine can count the cost paid any number of times: its mana value bounds how many times it can be,
// X is announced once, and a count of hybrid symbols doesn't hold as many ([HybridMana]).
func repeatableCost(c ManaCost) bool {
	return c.X == 0 && c.ManaValue() > 0 && c.Hybrid == (HybridMana{})
}
