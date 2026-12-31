package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const thing = "The Thing"

// TestTheThingGrowsAtCombatAfterANoncreatureSpell checks "Trample" and "At the beginning of combat on your turn, if you've cast a noncreature spell this turn, put
// four +1/+1 counters on The Thing.".
func TestTheThingGrowsAtCombatAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		opt  bool
		want int
	}{{true, 4}, {false, 0}} {
		g := mustPassToCombatAfterOpt(t, nil, c.opt, permanentsNamed(thing)...)

		wantCounters(t, g, thing, c.want)
		if !mustPermanentNamed(t, g, 0, thing).Keywords.Has(model.KeywordTrample) {
			t.Error("The Thing has no trample")
		}
	}
}

// TestTheThingPaidForDoublesTheCountersOnYourPermanents checks "Whenever The Thing attacks, you may pay {R}{G}{W}{U}. When you do, double the number of each kind of
// counter on any number of target permanents you control.".
func TestTheThingPaidForDoublesTheCountersOnYourPermanents(t *testing.T) {
	t.Parallel()

	both := model.CountersOf(model.CounterKindPlusOnePlusOne, 2).With(model.CounterKindCharge, 3)
	theirBears := engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}
	var offered []string
	g := mustGameChoosingAt(t, allOffered{&offered}, mainPhase(nil, with([]engine.Permanent{{Card: "Sol Ring", Counters: both}, theirBears},
		thing, "Mountain", "Forest", "Plains", "Island")...))

	mustAttackWith(t, g, []string{thing}, []model.PlayerID{1})
	mustResolveStack(t, g)

	if slices.Contains(offered, "Grizzly Bears") {
		t.Errorf("targets offered = %q, want your permanents alone", offered)
	}
	ring := mustPermanentNamed(t, g, 0, "Sol Ring").Counters
	if plus, charge := ring.Of(model.CounterKindPlusOnePlusOne), ring.Of(model.CounterKindCharge); plus != 4 || charge != 6 {
		t.Errorf("Sol Ring has %d +1/+1 and %d charge counters, want 4 and 6", plus, charge)
	}
	if got := countersOnNamed(g, 1, "Grizzly Bears", model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("their Grizzly Bears has %d counters, want 1", got)
	}
}

// allOffered chooses every target it may, recording the names of those offered.
type allOffered struct{ names *[]string }

func (a allOffered) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		for _, o := range c.Options {
			*a.names = append(*a.names, nameOf(v, o.Object))
		}
	}
	return allTargets{}.Choose(v, c)
}

// TestTheThingUnpaidDoublesNothing checks "you may pay ... When you do": without the mana, no counter is doubled.
func TestTheThingUnpaidDoublesNothing(t *testing.T) {
	t.Parallel()

	ring := engine.Permanent{Card: "Sol Ring", Counters: model.CountersOf(model.CounterKindCharge, 3)}
	g := mustGameChoosingAt(t, allTargets{}, mainPhase(nil, with([]engine.Permanent{ring}, thing)...))

	mustAttackWith(t, g, []string{thing}, []model.PlayerID{1})

	if got := countersOnNamed(g, 0, "Sol Ring", model.CounterKindCharge); got != 3 {
		t.Errorf("Sol Ring has %d charge counters, want 3", got)
	}
}
