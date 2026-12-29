package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// ptOf returns the power and toughness of player p's permanent of the name.
func ptOf(t *testing.T, g *engine.Game, p model.PlayerID, name string) [2]int {
	t.Helper()

	o := mustPermanentNamed(t, g, p, name)
	return [2]int{o.Power, o.Toughness}
}

// mustActivate has player 0 activate the ability of their permanent of the name, with the choices.
func mustActivate(t *testing.T, g *engine.Game, name string, ability int, choices engine.CastChoices) {
	t.Helper()

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, name).ID, ability, choices); err != nil {
		t.Fatalf("ActivateAbility(0, %s, %d) returned unexpected error: %v", name, ability, err)
	}
}

// targetingObject is the choices of an activation or a spell whose one target is the object.
func targetingObject(id model.ObjectID) engine.CastChoices {
	var choices engine.CastChoices
	choices.Targets = [][]model.Target{{model.TargetObject(id)}}
	return choices
}

// swamps returns n Swamps of player 0's.
func swamps(n int) []engine.Permanent {
	return permanentsNamed(slices.Repeat([]string{"Swamp"}, n)...)
}
