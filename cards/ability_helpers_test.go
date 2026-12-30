package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustActivateAndResolve has player 0 activate the ability of that index of their permanent of the name, with the targets of one instance of the word "target",
// and everyone pass until the stack is empty.
func mustActivateAndResolve(t *testing.T, g *engine.Game, name string, ability int, targets ...model.Target) {
	t.Helper()

	var choices engine.CastChoices
	if len(targets) > 0 {
		choices.Targets = [][]model.Target{targets}
	}
	mustActivate(t, g, name, ability, choices)
	mustResolveStack(t, g)
}

// lands returns n permanents of player 0 of the name.
func lands(name string, n int) []engine.Permanent {
	return permanentsNamed(slices.Repeat([]string{name}, n)...)
}

// assertCantActivate checks that player 0 can't activate the ability of that index of their permanent of the name, with the choices.
func assertCantActivate(t *testing.T, g *engine.Game, name string, ability int, choices engine.CastChoices) {
	t.Helper()

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, name).ID, ability, choices); err == nil {
		t.Errorf("ActivateAbility(0, %s, %d) returned no error, want it refused", name, ability)
	}
}
