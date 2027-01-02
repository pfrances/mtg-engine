package model

import "errors"

// Overload returns "Overload [cost]" (702.96a): the spell may be cast for that cost rather than its mana cost, and then reads "each" for every "target" in its text,
// a text change (612.1). each is what the spell does with its text so changed, which the card writes beside its spell ability, as an effect's instructions can't
// be rewritten: it takes no target (702.96b).
func Overload(cost Cost, each Effect) AlternativeCost {
	a := alternative(AlternativeCostKindOverload, cost)
	a.becomes = []Mod{OverloadedText{each: each}}
	return a
}

// OverloadedText is the text-changing effect of overload (702.96a, 613.1c): the spell's ability is the one its text reads once each "target" in it reads "each".
// Only [Overload] makes one.
type OverloadedText struct{ each Effect }

func (OverloadedText) isMod() {}

// Each returns what the spell does with its text changed.
func (t OverloadedText) Each() Effect { return t.each }

// checkOverload returns why the effect an overloaded spell has isn't one the engine can play, if the cost is one of overload and it isn't.
func (a AlternativeCost) checkOverload() error {
	for _, m := range a.becomes {
		if t, ok := m.(OverloadedText); ok {
			if t.each.announcement.choosesAsPut() {
				return errors.New("an overloaded spell that has targets or modes") // 702.96b
			}
			return t.each.check()
		}
	}
	return nil
}
