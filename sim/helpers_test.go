package sim_test

import (
	"slices"
	"sync"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

// sharedCatalog is the catalog of package cards, which every test's games share.
var sharedCatalog = sync.OnceValues(func() (*engine.Catalog, error) { return engine.NewCatalog(cards.All()...) }) //nolint:gochecknoglobals // a read-only lookup table, built once

// mustCatalog returns the catalog of package cards.
func mustCatalog(tb testing.TB) *engine.Catalog {
	tb.Helper()

	catalog, err := sharedCatalog()
	if err != nil {
		tb.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	return catalog
}

// agentGame starts the game at the start, with the cards of package cards and every check: each act done again, the cards' data checked as their abilities create it,
// the Chooser's choices checked,
// and every cache and fast path computed again at each read, told to [testReport].
func agentGame(t *testing.T, s engine.Start) *engine.Game {
	t.Helper()

	return agentGameOf(t, mustCatalog(t), s)
}

// agentGameOf is [agentGame] with the cards of the catalog.
func agentGameOf(t *testing.T, catalog *engine.Catalog, s engine.Start) *engine.Game {
	t.Helper()

	cfg := engine.Config{
		Format: model.FormatNoCommander, Catalog: catalog,
		Checks: engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: testReport(t)},
	}
	g, err := engine.NewGameAt(cfg, s)
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", s, err)
	}
	return g
}

// testReport returns a report of what a test game's checks tell that fails the test on the first thing told, as it is told: a stale cache read at each read would tell it thousands of times.
// It is safe for the clones of the game, which share it.
func testReport(tb testing.TB) func(error) {
	tb.Helper()

	var once sync.Once
	return func(err error) {
		once.Do(func() { tb.Errorf("a check of the game: %v", err) })
	}
}

// agentStart returns the start of a four-player game on turn 5, player 0's, as the step begins, each player at 20 life with Islands to draw and an empty hand,
// with the permanents on the battlefield: each under its owner's control since their turn began, so none is summoning sick.
func agentStart(step model.Step, battlefield ...engine.Permanent) engine.Start {
	players := make([]engine.PlayerStart, 4)
	for p := range players {
		players[p] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island", "Island")}
	}
	return engine.Start{Turn: 5, Active: 0, Step: step, Players: players, Battlefield: battlefield}
}

// owned returns the permanents of the cards, owned by player p, who controls them.
func owned(p model.PlayerID, names ...string) []engine.Permanent {
	permanents := make([]engine.Permanent, len(names))
	for i, name := range names {
		permanents[i] = engine.Permanent{Card: name, Owner: p, EnteredUnder: p}
	}
	return permanents
}

// times returns the name n times.
func times(n int, name string) []string { return slices.Repeat([]string{name}, n) }

// mustPass has player p, who has priority, pass it (117.3d).
func mustPass(tb testing.TB, g *engine.Game, p model.PlayerID) {
	tb.Helper()

	if err := g.PassPriority(p); err != nil {
		tb.Fatalf("PassPriority(%d) on turn %d, %v returned unexpected error: %v", p, g.Turn(), g.Step(), err)
	}
}

// waitedOn returns the player the game waits on; 0 once it is over.
func waitedOn(g *engine.Game) model.PlayerID {
	q, _ := g.Question()
	return q.Player
}

// mustObject returns what Game.Object reads of the object, which the game has had.
func mustObject(t *testing.T, g *engine.Game, id model.ObjectID) engine.Object {
	t.Helper()

	o, ok := g.Object(id)
	if !ok {
		t.Fatalf("Object(%d) ok = false, want the object", id)
	}
	return o
}

// mustPlayer returns what Game.Player reads of the player, who is one of the game.
func mustPlayer(t *testing.T, g *engine.Game, p model.PlayerID) engine.Player {
	t.Helper()

	player, ok := g.Player(p)
	if !ok {
		t.Fatalf("Player(%d) ok = false, want a player of the game", p)
	}
	return player
}

// castAction returns the action of player 0 that casts the card of their hand with the name, and stops the test unless it is payable.
func castAction(t *testing.T, g *engine.Game, name string) engine.Action {
	t.Helper()

	for _, act := range g.Actions(0) {
		if o, _ := g.Object(act.Object); act.Kind == engine.ActionKindCast && o.Name == name && act.Payable {
			return act
		}
	}
	t.Fatalf("Actions(0) = %+v, want a cast of %s that is payable", g.Actions(0), name)
	return engine.Action{}
}
