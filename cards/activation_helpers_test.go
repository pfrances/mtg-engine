package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustListedActivation returns the action player 0's actions list for the activated ability of the permanent.
func mustListedActivation(t *testing.T, g *engine.Game, id model.ObjectID) engine.Action {
	t.Helper()

	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindActivate && a.Object == id })
	if i < 0 {
		t.Fatalf("Actions(0) lists no activated ability of %s", nameOf(g, id))
	}
	return actions[i]
}
