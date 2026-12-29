package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestFleshbagMarauderHasEachPlayerSacrificeACreature checks "When this creature enters, each player sacrifices a creature of their choice.".
func TestFleshbagMarauderHasEachPlayerSacrificeACreature(t *testing.T) {
	t.Parallel()

	s := threePlayers(with(theirs("Hill Giant"), "Swamp", "Swamp", "Swamp", "Grizzly Bears")...)
	s.Players[0].Hand = []string{"Fleshbag Marauder"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2})
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Fleshbag Marauder")

	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("player 1 keeps %d creatures, want none", got)
	}
	if got := len(g.Permanents(2)); got != 0 {
		t.Errorf("player 2 keeps %d creatures, want none", got)
	}
	if got := countNamed(g, 0, "Grizzly Bears") + countNamed(g, 0, "Fleshbag Marauder"); got != 1 {
		t.Errorf("player 0 keeps %d creatures, want 1 of the two", got)
	}
}

// TestFleshbagMarauderSacrificesItselfAsYourOnlyCreature checks "a creature", not "another".
func TestFleshbagMarauderSacrificesItselfAsYourOnlyCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Fleshbag Marauder"}, swamps(3)...))

	mustCastAndResolve(t, g, "Fleshbag Marauder")

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Fleshbag Marauder"}) {
		t.Errorf("Graveyard(0) = %q, want Fleshbag Marauder", got)
	}
}
