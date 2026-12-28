package triggering

import (
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// additionalReading is what telling how many additional times an ability triggers asks.
type additionalReading interface {
	AdditionalTriggerRules() []rules.Rule[model.AdditionalTriggerOnEntering]
}

// additional is what one batch of events needs to tell how many times the abilities of permanents trigger (603.2d). The rules in force are read
// once, and only for a batch in which something that entered the battlefield causes an ability to trigger.
type additional struct {
	g     additionalReading
	rules []rules.Rule[model.AdditionalTriggerOnEntering]
	read  bool
}

// add returns the triggerings of one ability of a permanent with, after each, one more for each rule in force that says it triggers an additional time.
// Each additional one has the causes and the determined values of the triggering, and is put on the stack with choices of its own (603.2d).
func (a *additional) add(found []foundTrigger) []foundTrigger {
	var all []foundTrigger
	for i, f := range found {
		n := a.times(f)
		if n > 0 && all == nil {
			all = slices.Clone(found[:i])
		}
		if all != nil {
			all = append(all, f)
		}
		for range n {
			all = append(all, f)
		}
	}
	if all == nil {
		return found
	}
	return all
}

// times returns how many additional times the ability triggers as f.
func (a *additional) times(f foundTrigger) int {
	var entered []model.ObjectID
	for _, e := range f.triggering.Causes() {
		if e, ok := e.(model.EnteredZone); ok && e.To == model.ZoneBattlefield {
			entered = append(entered, e.Object)
		}
	}
	if len(entered) == 0 {
		return 0
	}
	if !a.read {
		a.rules, a.read = a.g.AdditionalTriggerRules(), true
	}
	n := 0
	for i := range a.rules {
		r := &a.rules[i]
		if r.Covers(r.View.Object(f.Source)) && slices.ContainsFunc(entered, func(id model.ObjectID) bool { return r.Mod.Entering.Matches(r.View, r.View.Object(id)) }) {
			n++
		}
	}
	return n
}
