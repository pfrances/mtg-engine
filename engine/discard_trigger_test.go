package engine_test

// Megrim: "Whenever an opponent discards a card, this enchantment deals 2 damage to that player."
// Marauding Mako: "Whenever you discard one or more cards, put that many +1/+1 counters on this creature."
// Mind Rot: "Target player discards two cards." Careful Study: "Draw two cards, then discard two cards."
// Thrill of Possibility: "As an additional cost to cast this spell, discard a card. Draw two cards."

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_2c_AnAbilityTriggersOnceForEachCardDiscarded checks 603.2c, 701.9a: two cards discarded at once by Mind Rot trigger Megrim twice,
// and Megrim's controller discarding none of them, only the opponent is dealt damage.
func TestRule603_2c_AnAbilityTriggersOnceForEachCardDiscarded(t *testing.T) {
	t.Parallel()

	s := discardStart("Mind Rot", nil, nil, []string{"Forest", "Forest"}, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Megrim"})
	g := mustStartAt(t, engine.Config{}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 1})})

	if got := []int{g.Life(0), g.Life(1)}; got[0] != 20 || got[1] != 16 {
		t.Errorf("life totals = %v, want [20 16]", got)
	}
}

// TestRule603_2_AnAbilityNamingOpponentsIgnoresItsControllersDiscard checks 603.2: Megrim's controller discarding two cards to Mind Rot triggers nothing.
func TestRule603_2_AnAbilityNamingOpponentsIgnoresItsControllersDiscard(t *testing.T) {
	t.Parallel()

	s := discardStart("Mind Rot", []string{"Forest", "Forest"}, nil, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Megrim"})
	g := mustStartAt(t, engine.Config{}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 0})})

	if got := []int{g.Life(0), g.Life(1)}; got[0] != 20 || got[1] != 20 {
		t.Errorf("life totals = %v, want [20 20]", got)
	}
}

// TestRule603_2c_OneOrMoreCardsDiscardedAtOnceTriggerItOnce checks 603.2c: the two cards Careful Study has its caster discard at once trigger
// Marauding Mako a single time, and both count.
func TestRule603_2c_OneOrMoreCardsDiscardedAtOnceTriggerItOnce(t *testing.T) {
	t.Parallel()

	s := discardStart("Careful Study", nil, []string{"Forest", "Forest"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Marauding Mako"})
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Careful Study) returned unexpected error: %v", err)
	}
	passAll(g)
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("%d objects on the stack after the discard, want Marauding Mako's ability", got)
	}
	resolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Marauding Mako"), model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Marauding Mako has %d +1/+1 counters, want 2", got)
	}
}

// TestRule701_9a_ACardDiscardedAsACostIsDiscarded checks 701.9a, 601.2h: the card discarded to cast Thrill of Possibility triggers Marauding Mako
// as it is paid, above the spell.
func TestRule701_9a_ACardDiscardedAsACostIsDiscarded(t *testing.T) {
	t.Parallel()

	s := discardStart("Thrill of Possibility", []string{"Forest"}, []string{"Island", "Island"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Marauding Mako"})
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.CastSpell(0, g.Hand(0)[0], naming(g.Hand(0)[1])); err != nil {
		t.Fatalf("CastSpell(Thrill of Possibility) returned unexpected error: %v", err)
	}
	if got := len(g.Stack()); got != 2 {
		t.Fatalf("%d objects on the stack once the cost is paid, want the spell and Marauding Mako's ability", got)
	}
	resolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Marauding Mako"), model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Marauding Mako has %d +1/+1 counters, want 1", got)
	}
}

// TestRule514_1_ACardDiscardedForHandSizeIsDiscarded checks 514.1, 514.3a: the card its opponent discards in their cleanup step triggers Megrim,
// whose ability is put on the stack then.
func TestRule514_1_ACardDiscardedForHandSizeIsDiscarded(t *testing.T) {
	t.Parallel()

	eight := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 4, Active: 1, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: eight}},
		Battlefield: []engine.Permanent{{Card: "Megrim"}},
	})

	passAll(g)
	if got := g.Step(); got != model.StepCleanup || len(g.Stack()) != 1 {
		t.Fatalf("step %v with %d objects on the stack, want Megrim's ability in the cleanup step", got, len(g.Stack()))
	}
	resolveStack(t, g)

	if got := g.Life(1); got != 18 {
		t.Errorf("Life(1) = %d, want 18", got)
	}
}
