package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule122_1d_AStunCounterIsRemovedInsteadOfUntappingInTheUntapStep checks 122.1d, 502.3: each of player 0's untap steps removes one of the two counters and leaves the creature tapped,
// and the third untaps it. An untapped creature would not become untapped, and keeps its counter (701.26b).
func TestRule122_1d_AStunCounterIsRemovedInsteadOfUntappingInTheUntapStep(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, longStart(
		withStunCounters(engine.Permanent{Card: "Grizzly Bears"}, 2, true), withStunCounters(engine.Permanent{Card: "Grizzly Bears"}, 1, false)))

	for _, next := range []struct {
		turn, counters int
		tapped         bool
	}{{5, 1, true}, {7, 0, true}, {9, 0, false}} {
		mustPassUntil(t, g, next.turn, model.StepPrecombatMain)
		wantStunCountersAndTapped(t, g, 1, next.counters, next.tapped)
		wantStunCountersAndTapped(t, g, 2, 1, false)
	}
}

// TestRule122_1d_AStunCounterIsRemovedInsteadOfUntappingByAnEffect checks 122.1d: Act of Treason untaps the creature it takes.
func TestRule122_1d_AStunCounterIsRemovedInsteadOfUntappingByAnEffect(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, withStunCounters(permanentOfPlayer(1, "Grizzly Bears"), 2, true)))

	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(1)}}},
		model.ColorRed, model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)

	wantStunCountersAndTapped(t, g, 1, 1, true)
}

// TestRule122_1d_APermanentThatDoesntUntapKeepsItsStunCounter checks 122.1d, 502.3, 701.43a: an exerted creature would not become untapped in that untap step,
// so its counter is removed in the next one.
func TestRule122_1d_APermanentThatDoesntUntapKeepsItsStunCounter(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, longStart(withStunCounters(engine.Permanent{Card: "Combat Celebrant"}, 1, false)))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1, Exert: true})

	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantStunCountersAndTapped(t, g, 1, 1, true)
	mustPassUntil(t, g, 7, model.StepPrecombatMain)
	wantStunCountersAndTapped(t, g, 1, 0, true)
}

// TestRule734_1_AReversedDeclarationOfAttackersRemovesNoStunCounter checks 122.1d, 734.1: player 0 taps Grizzly Bears to attack and Birds of Paradise for mana,
// then stops paying for Propaganda. Reversing the taps is no untapping, so both are untapped with their counters.
func TestRule734_1_AReversedDeclarationOfAttackersRemovesNoStunCounter(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: stopsPayingAfterOne()}, startAt(model.StepPrecombatMain,
		withStunCounters(engine.Permanent{Card: "Grizzly Bears"}, 1, false), withStunCounters(engine.Permanent{Card: "Birds of Paradise"}, 1, false),
		permanentOfPlayer(1, "Propaganda")))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})
	if !errors.Is(err, engine.ErrNotEnoughMana) || errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("DeclareAttackers error = %v, want %v alone", err, engine.ErrNotEnoughMana)
	}

	wantStunCountersAndTapped(t, g, 1, 1, false)
	wantStunCountersAndTapped(t, g, 2, 1, false)
}

// withStunCounters returns the permanent with n stun counters, tapped or not.
func withStunCounters(permanent engine.Permanent, n int, tapped bool) engine.Permanent {
	permanent.Counters = model.CountersOf(model.CounterKindStun, n)
	permanent.Tapped = tapped
	return permanent
}

// longStart is [startAt] in the precombat main phase, with libraries that last the turns the test plays.
func longStart(battlefield ...engine.Permanent) engine.Start {
	s := startAt(model.StepPrecombatMain, battlefield...)
	for i := range s.Players {
		s.Players[i].Library = engine.NewLibrary(slices.Repeat([]string{"Island"}, 5)...)
	}
	return s
}

func wantStunCountersAndTapped(t *testing.T, g *engine.Game, id model.ObjectID, counters int, tapped bool) {
	t.Helper()

	if got := mustObject(t, g, id).Counters.Of(model.CounterKindStun); got != counters || isTapped(g, id) != tapped {
		t.Errorf("object %d at turn %d: stun counters = %d, tapped = %t, want %d and %t", id, g.Turn(), got, isTapped(g, id), counters, tapped)
	}
}
