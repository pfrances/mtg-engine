package triggering

import (
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// additional is what one batch of events needs to tell how many times the abilities of permanents trigger (603.2d). For an ability that looks back in time
// (603.10a), the rules in force are those of the permanents there were before the batch, as its sources are; for the others, state triggers included, of those
// there are after it. Each list is read once, and only for a batch in which an ability of a permanent triggers that reads it.
type additional struct {
	w             *world.State
	events        []model.Event
	before, after additionalRules
}

// additionalRules are the rules in force that say abilities trigger an additional time, once read.
type additionalRules struct {
	rules []rules.Rule[model.AdditionalTrigger]
	read  bool
}

// beforeBatch is the game with the permanents there were before a batch: those that left the battlefield in it, as they last existed, and not those that entered it.
type beforeBatch struct {
	*world.State

	permanents []model.ObjectID
}

// Battlefield returns the permanents there were before the batch.
func (b beforeBatch) Battlefield() []model.ObjectID { return b.permanents }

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
	causes := f.triggering.Causes()
	if len(causes) == 0 {
		causes = []model.Event{nil} // a state trigger (603.8)
	}
	inForce := a.inForce(slices.ContainsFunc(causes, looksBack))
	n := 0
	for i := range inForce {
		r := &inForce[i]
		if r.Covers(r.View.Object(f.Source)) && slices.ContainsFunc(causes, func(e model.Event) bool { return r.Mod.CausedBy(r.View, e) }) {
			n++
		}
	}
	return n
}

// inForce returns the rules in force after the batch, or before it for an ability that looks back.
func (a *additional) inForce(back bool) []rules.Rule[model.AdditionalTrigger] {
	if !back {
		if !a.after.read {
			a.after = additionalRules{rules: rules.InForce[model.AdditionalTrigger](a.w), read: true}
		}
		return a.after.rules
	}
	if !a.before.read {
		game := beforeBatch{State: a.w, permanents: a.permanentsBefore()}
		a.before = additionalRules{rules: rules.InForce[model.AdditionalTrigger](game), read: true}
	}
	return a.before.rules
}

// permanentsBefore returns the permanents there were before the batch.
func (a *additional) permanentsBefore() []model.ObjectID {
	var entered, left []model.ObjectID
	for _, e := range a.events {
		switch e := e.(type) { //nolint:gochecksumtype // only the zone changes move permanents
		case model.EnteredZone:
			entered = append(entered, e.Object)
		case model.LeftZone:
			if e.From == model.ZoneBattlefield {
				left = append(left, e.Object)
			}
		default: // the other events move no object
		}
	}
	permanents := slices.Concat(a.w.Battlefield(), left)
	return slices.DeleteFunc(permanents, func(id model.ObjectID) bool { return slices.Contains(entered, id) })
}
