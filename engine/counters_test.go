package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule122_1a_PlusOneCountersAddToPowerAndToughness checks 122.1a, 613.4c: each +1/+1 counter on a creature adds 1 to its power and 1 to its toughness.
func TestRule122_1a_PlusOneCountersAddToPowerAndToughness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 2)

	if got := g.Power(bears); got != 4 {
		t.Errorf("Power(Grizzly Bears) with two +1/+1 counters = %d, want 4", got)
	}
	if got := g.Toughness(bears); got != 4 {
		t.Errorf("Toughness(Grizzly Bears) with two +1/+1 counters = %d, want 4", got)
	}
}

// TestRule704_5q_PlusOneAndMinusOneCountersAnnihilate checks 704.5q: a permanent with both +1/+1 and -1/-1 counters on it loses N of each as a state-based action,
// N being the smaller of the two numbers.
func TestRule704_5q_PlusOneAndMinusOneCountersAnnihilate(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 3)
	engine.PutCounters(g, bears, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // state-based actions are checked as player 1 would receive priority

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2", got)
	}
	if got := g.Counters(bears, model.CounterKindMinusOneMinusOne); got != 0 {
		t.Errorf("Counters(Grizzly Bears, -1/-1) = %d, want 0", got)
	}
}

// TestRule701_34a_ProliferateGivesAnotherCounterOfEachKind checks 701.34a: to proliferate, a player chooses permanents and players that have a counter,
// and gives each one more counter of each kind it has. Atraxa's ability proliferates as it resolves, and DefaultChooser picks what helps its controller:
// their own permanents with +1/+1 counters, the -1/-1 counters on other players' permanents, and opponents' poison counters.
func TestRule701_34a_ProliferateGivesAnotherCounterOfEachKind(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	ownBears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	opponentsBears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	opponentsGiant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.PutCounters(g, ownBears, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, opponentsBears, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, opponentsGiant, model.CounterKindMinusOneMinusOne, 1)
	engine.GivePoisonCounters(g, 0, 1)
	engine.GivePoisonCounters(g, 1, 1)
	mustPassUntil(t, g, 1, model.StepEnd) // Atraxa's ability triggers

	passAll(t, g) // it resolves

	if got := len(g.Stack()); got != 0 {
		t.Fatalf("len(Stack()) = %d, want 0: Atraxa's ability has resolved", got)
	}
	counters := []struct {
		name string
		id   model.ObjectID
		kind model.CounterKind
		want int
	}{
		{name: "player 0's Grizzly Bears, +1/+1", id: ownBears, kind: model.CounterKindPlusOnePlusOne, want: 2},
		{name: "player 1's Grizzly Bears, +1/+1", id: opponentsBears, kind: model.CounterKindPlusOnePlusOne, want: 1},
		{name: "player 2's Hill Giant, -1/-1", id: opponentsGiant, kind: model.CounterKindMinusOneMinusOne, want: 2},
	}
	for _, c := range counters {
		if got := g.Counters(c.id, c.kind); got != c.want {
			t.Errorf("Counters(%s) = %d, want %d", c.name, got, c.want)
		}
	}
	if got := g.PoisonCounters(0); got != 1 {
		t.Errorf("PoisonCounters(0) = %d, want 1", got)
	}
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
}

// TestRule701_34a_ProliferateAmongWhatHasACounter checks 701.34a, 800.4a: a player who proliferates chooses among the permanents and players with a counter,
// not an object that is no longer a permanent, nor a player who has left the game.
func TestRule701_34a_ProliferateAmongWhatHasACounter(t *testing.T) {
	t.Parallel()

	var offered []choices.Option
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		offered = c.Options
		return []int{1}
	}})
	countered := engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutCounters(g, countered, model.CounterKindPlusOnePlusOne, 1)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	exiled := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, exiled, model.CounterKindPlusOnePlusOne, 1)
	engine.ExilePermanent(g, exiled)
	engine.GivePoisonCounters(g, 1, 1)
	engine.GivePoisonCounters(g, 3, 10)
	mustPassUntil(t, g, 1, model.StepEnd) // player 3 loses on the way; Atraxa's ability triggers
	if !g.HasLost(3) {
		t.Fatalf("HasLost(3) at 10 poison counters = false, want true")
	}

	passAll(t, g) // it resolves

	if want := []choices.Option{{Kind: choices.OptionKindObject, Object: countered}, {Kind: choices.OptionKindPlayer, Player: 1}}; !slices.Equal(offered, want) {
		t.Errorf("options = %+v, want %+v", offered, want)
	}
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
	if got := g.Counters(countered, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(Atraxa, +1/+1) = %d, want 1", got)
	}
}
