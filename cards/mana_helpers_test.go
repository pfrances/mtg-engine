package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// mustPayTwoBlackWith casts Sign in Blood, whose cost is {B}{B}, with a Swamp and the untapped permanent of the name, which must then make {B}.
func mustPayTwoBlackWith(t *testing.T, name string) {
	t.Helper()

	g := mustGameAt(t, mainPhase([]string{"Sign in Blood"}, permanentsNamed("Swamp", name)...))

	mustCast(t, g, "Sign in Blood", model.TargetPlayer(0))
}
