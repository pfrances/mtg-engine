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

// names returns the names of the objects, in their order.
func names(g *engine.Game, ids []model.ObjectID) []string {
	var out []string
	for _, id := range ids {
		out = append(out, g.Name(id))
	}
	return out
}

// mustResolveStack has the players pass priority until the stack is empty.
func mustResolveStack(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 20 {
		if len(g.Stack()) == 0 {
			return
		}
		g.PassPriority()
	}
	t.Fatalf("the stack still holds %v after 20 passes", names(g, g.Stack()))
}

// targetNames returns the names of the permanents the card of the active player's hand can target as it is cast.
func targetNames(g *engine.Game, card model.ObjectID) []string {
	var out []string
	for _, m := range g.CastOptions(g.ActivePlayer(), card, engine.CastChoices{}).Modes {
		for _, t := range m.Targets {
			for _, c := range t.Candidates {
				out = append(out, g.Name(c.Object))
			}
		}
	}
	return out
}
