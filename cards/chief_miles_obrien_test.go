package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestChiefMilesOBrienDoublesEachKindOfCounterOnAnArtifactOrCreatureYouControl checks "Whenever you draw your second card each turn, double the number of each kind
// of counter on target artifact or creature you control." (701.10e).
func TestChiefMilesOBrienDoublesEachKindOfCounterOnAnArtifactOrCreatureYouControl(t *testing.T) {
	t.Parallel()

	countered := model.CountersOf(model.CounterKindPlusOnePlusOne, 2).With(model.CounterKindCharge, 1).With(model.CounterKindFlying, 1)
	s := carefulStudyStart()
	s.Battlefield = append(s.Battlefield,
		engine.Permanent{Card: "Sol Ring", Counters: countered},
		engine.Permanent{Card: "Chief Miles O'Brien"},
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Counters: countered},
		engine.Permanent{Card: "Island", Counters: countered},
	)
	var candidates []string
	g := mustGameChoosingAt(t, seeingTargets{&candidates}, s)

	mustCastFromHandAndResolve(t, g)

	slices.Sort(candidates)
	if want := []string{"Chief Miles O'Brien", "Sol Ring"}; !slices.Equal(candidates, want) {
		t.Errorf("targets = %q, want %q", candidates, want)
	}
	ring := mustPermanentNamed(t, g, 0, "Sol Ring").Counters
	for _, test := range []struct {
		kind model.CounterKind
		want int
	}{{model.CounterKindPlusOnePlusOne, 4}, {model.CounterKindCharge, 2}, {model.CounterKindFlying, 2}} {
		if got := ring.Of(test.kind); got != test.want {
			t.Errorf("Sol Ring has %d counters of kind %v, want %d", got, test.kind, test.want)
		}
	}
}

// TestChiefMilesOBrienIgnoresTheFirstCardDrawn checks "Whenever you draw your second card each turn": Opt draws only the first.
func TestChiefMilesOBrienIgnoresTheFirstCardDrawn(t *testing.T) {
	t.Parallel()

	s := searchStart("Opt", "Forest", "Forest")
	s.Battlefield = []engine.Permanent{{Card: "Island"}, {Card: "Sol Ring", Counters: model.CountersOf(model.CounterKindCharge, 1)}, {Card: "Chief Miles O'Brien"}}
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Sol Ring").Counters.Of(model.CounterKindCharge); got != 1 {
		t.Errorf("Sol Ring has %d charge counters, want 1", got)
	}
}

// seeingTargets records the targets offered, takes the first, and chooses as [engine.DefaultChooser] does otherwise.
type seeingTargets struct{ offered *[]string }

func (s seeingTargets) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		for _, o := range c.Options {
			*s.offered = append(*s.offered, nameOf(v, o.Object))
		}
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
