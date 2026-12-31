package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestOverlordOfTheMistmoorsCastForItsImpendingCostIsNotACreatureUntilItsTimeCountersAreGone covers impending (702.176a).
func TestOverlordOfTheMistmoorsCastForItsImpendingCostIsNotACreatureUntilItsTimeCountersAreGone(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Overlord of the Mistmoors"}, permanentsNamed("Plains", "Plains", "Plains", "Plains")...)
	for p := range s.Players {
		s.Players[p].Library = []string{"Forest", "Forest", "Forest", "Forest", "Forest"}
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
