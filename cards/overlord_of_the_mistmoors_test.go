package cards_test

import (
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestOverlordOfTheMistmoorsCastForItsImpendingCostIsNotACreatureUntilItsTimeCountersAreGone covers impending (702.176a).
func TestOverlordOfTheMistmoorsCastForItsImpendingCostIsNotACreatureUntilItsTimeCountersAreGone(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Overlord of the Mistmoors"}, permanentsNamed("Plains", "Plains", "Plains", "Plains")...)
	for p := range s.Players {
		s.Players[p].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest")
	}
	g := mustGameAt(t, s)

	err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindImpending}})
	if err != nil {
		t.Fatalf("CastSpell(0, Overlord of the Mistmoors, impending) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	// check verifies the time counters on the Overlord and whether it is a creature, with its creature types only then (205.1a).
	check := func(counters int) {
		t.Helper()

		o := mustPermanentNamed(t, g, 0, "Overlord of the Mistmoors")
		creature := counters == 0
		if got := o.Counters.Of(model.CounterKindTime); got != counters {
			t.Errorf("turn %d: time counters = %d, want %d", g.Turn(), got, counters)
		}
		if got := o.Types.Has(model.CardTypeCreature); got != creature {
			t.Errorf("turn %d: it is a creature = %t, want %t", g.Turn(), got, creature)
		}
		if got := o.Subtypes.Len() > 0; got != creature {
			t.Errorf("turn %d: subtypes = %v, want creature types only if it is a creature", g.Turn(), o.Subtypes)
		}
		if !o.Types.Has(model.CardTypeEnchantment) {
			t.Errorf("turn %d: it isn't an enchantment", g.Turn())
		}
	}

	check(4)
	if got := countNamed(g, 0, "Insect Token"); got != 2 {
		t.Errorf("Insect tokens after it entered = %d, want 2", got)
	}
	for i, turn := range []int{3, 5, 7, 9} {
		mustPassTo(t, g, turn, model.StepEnd)
		mustResolveStack(t, g)
		check(3 - i)
	}
}

func TestOverlordOfTheMistmoorsCastForItsManaCostEntersAsACreatureWithNoTimeCounter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Overlord of the Mistmoors"},
		permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")...))
	mustCastFromHandAndResolve(t, g)

	o := mustPermanentNamed(t, g, 0, "Overlord of the Mistmoors")
	if !o.Types.Has(model.CardTypeCreature) || o.Counters.Of(model.CounterKindTime) != 0 {
		t.Errorf("Overlord = %v with %d time counters, want a creature with none", o.Types, o.Counters.Of(model.CounterKindTime))
	}
	if got := countNamed(g, 0, "Insect Token"); got != 2 {
		t.Errorf("Insect tokens after it entered = %d, want 2", got)
	}
}

// TestOverlordOfTheMistmoorsWithItsTimeCountersIsNoCreatureToTheEffectsAppliedNext covers impending (702.176a) and 614.12: once the time counters are among those
// it would enter with, Master Biomancer and Conclave Mentor see no creature, and Master Biomancer applied first gives it counters the Mentor adds to only if it stays one.
func TestOverlordOfTheMistmoorsWithItsTimeCountersIsNoCreatureToTheEffectsAppliedNext(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		first string // in the text of the replacement effect applied first
		want  int    // +1/+1 counters
	}{
		{"its time counters first", "time counter", 0},
		{"Master Biomancer first", "+1/+1 counters", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, applyingFirst(tt.first), mainPhase([]string{"Overlord of the Mistmoors"},
				permanentsNamed("Plains", "Plains", "Plains", "Plains", "Master Biomancer", "Conclave Mentor")...))

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindImpending}})
			if err != nil {
				t.Fatalf("CastSpell(0, Overlord of the Mistmoors, impending) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			o := mustPermanentNamed(t, g, 0, "Overlord of the Mistmoors")
			if got := o.Counters.Of(model.CounterKindPlusOnePlusOne); got != tt.want {
				t.Errorf("+1/+1 counters = %d, want %d", got, tt.want)
			}
		})
	}
}

// applyingFirst is a Chooser that applies first the replacement effect whose text contains it.
type applyingFirst string

func (a applyingFirst) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionApplyReplacement {
		if i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return strings.Contains(o.Text, string(a)) }); i >= 0 {
			return []int{i}, true
		}
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
