package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMRessCreatesTwoOfficersAsALandEnters checks "Landfall — Whenever a land you control enters, create two 1/1 red Officer creature tokens.".
func TestMRessCreatesTwoOfficersAsALandEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, landfallStart("M'Ress, Crew Coordinator"))

	mustPlayFirstAndResolve(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"M'Ress, Crew Coordinator", "Forest", "Officer Token", "Officer Token"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}

// landfallStart is a start of player 0's main phase in which they control the permanents and hold a Forest.
func landfallStart(permanents ...string) engine.Start {
	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Forest"}}, {Life: 20}}}
	for _, name := range permanents {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return s
}

// mustPlayFirstAndResolve has player 0 play the first card of their hand as a land, and resolves what that triggers.
func mustPlayFirstAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", mustObject(t, g, g.Hand(0)[0]).Name, err)
	}
	mustResolveStack(t, g)
}
