package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule122_1a_PlusOneCountersAddToPowerAndToughness checks 122.1a, 613.4c: each +1/+1 counter on a creature adds 1 to its power and 1 to its toughness.
func TestRule122_1a_PlusOneCountersAddToPowerAndToughness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 2)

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
	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 3)
	engine.PutCounters(g, bears, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // state-based actions are checked as player 1 would receive priority

	if got := g.Counters(bears, engine.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2", got)
	}
	if got := g.Counters(bears, engine.CounterKindMinusOneMinusOne); got != 0 {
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
	engine.PutCounters(g, ownBears, engine.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, opponentsBears, engine.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, opponentsGiant, engine.CounterKindMinusOneMinusOne, 1)
	engine.GivePoisonCounters(g, 0, 1)
	engine.GivePoisonCounters(g, 1, 1)
	mustPassUntil(t, g, 1, engine.StepEnd) // Atraxa's ability triggers

	passAll(g) // it resolves

	if got := len(g.Stack()); got != 0 {
		t.Fatalf("len(Stack()) = %d, want 0: Atraxa's ability has resolved", got)
	}
	counters := []struct {
		name string
		id   engine.ObjectID
		kind engine.CounterKind
		want int
	}{
		{name: "player 0's Grizzly Bears, +1/+1", id: ownBears, kind: engine.CounterKindPlusOnePlusOne, want: 2},
		{name: "player 1's Grizzly Bears, +1/+1", id: opponentsBears, kind: engine.CounterKindPlusOnePlusOne, want: 1},
		{name: "player 2's Hill Giant, -1/-1", id: opponentsGiant, kind: engine.CounterKindMinusOneMinusOne, want: 2},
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

// fixedProliferateChooser proliferates the permanents and players it holds, whatever the game, and chooses everything else as DefaultChooser does.
type fixedProliferateChooser struct {
	engine.DefaultChooser

	permanents []engine.ObjectID
	players    []engine.PlayerID
}

func (c fixedProliferateChooser) Proliferate(*engine.Game, engine.PlayerID) (permanents []engine.ObjectID, players []engine.PlayerID) {
	return c.permanents, c.players
}

// TestRule701_34a_ProliferateSkipsWhatIsNoLongerThere checks 701.34a, 800.4a: proliferating gives no counter to a chosen object that is no longer a permanent,
// nor to a chosen player who has left the game, and still gives one to the rest of what was chosen.
func TestRule701_34a_ProliferateSkipsWhatIsNoLongerThere(t *testing.T) {
	t.Parallel()

	const noObject engine.ObjectID = 1 << 20 // an ID no object has had
	chooser := &fixedProliferateChooser{players: []engine.PlayerID{1, 3}}
	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOntoBattlefield(g, 0, atraxa)
	exiled := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, exiled, engine.CounterKindPlusOnePlusOne, 1)
	engine.ExilePermanent(g, exiled)
	chooser.permanents = []engine.ObjectID{exiled, noObject}
	engine.GivePoisonCounters(g, 1, 1)
	engine.GivePoisonCounters(g, 3, 10)
	mustPassUntil(t, g, 1, engine.StepEnd) // player 3 loses on the way; Atraxa's ability triggers
	if !g.HasLost(3) {
		t.Fatalf("HasLost(3) at 10 poison counters = false, want true")
	}

	passAll(g) // it resolves

	if got := g.Counters(exiled, engine.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(exiled Grizzly Bears, +1/+1) = %d, want 1", got)
	}
	if got := g.PoisonCounters(3); got != 10 {
		t.Errorf("PoisonCounters(3) = %d, want 10", got)
	}
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
}
