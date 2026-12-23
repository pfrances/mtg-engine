package cards_test

import (
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustGameAt starts a game of the cards of the catalog at the state, with every check of the engine.
func mustGameAt(t *testing.T, s engine.Start) *engine.Game {
	t.Helper()

	catalog, err := engine.NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	g, err := engine.NewGameAt(engine.Config{
		Format:  model.FormatNoCommander,
		Catalog: catalog,
		Checks:  engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: func(err error) { t.Error(err) }},
	}, s)
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", s, err)
	}
	return g
}

// landsPlayedThisTurn has the active player try to play each card of their hand as a land, and returns how many the game accepted.
func landsPlayedThisTurn(g *engine.Game) int {
	n := 0
	for _, id := range g.Hand(g.ActivePlayer()) {
		if _, err := g.PlayLand(g.ActivePlayer(), id); err == nil {
			n++
		}
	}
	return n
}
