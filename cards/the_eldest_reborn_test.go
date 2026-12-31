package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheEldestRebornsChaptersTakeFromTheOpponentsThenReturnACreature checks its three chapters over three of its controller's turns: "Each opponent sacrifices
// a creature or planeswalker of their choice", "Each opponent discards a card", "Put target creature or planeswalker card from a graveyard onto the battlefield
// under your control".
func TestTheEldestRebornsChaptersTakeFromTheOpponentsThenReturnACreature(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"The Eldest Reborn"}, Library: engine.NewLibrary(islands...)},
			{Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary(islands...)},
		},
		Battlefield: []engine.Permanent{
			{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	})

	mustCastFromHandAndResolve(t, g)
	if got := names(g, g.Graveyard(1)); len(got) != 1 || got[0] != "Grizzly Bears" {
		t.Fatalf("Graveyard(1) after chapter I = %q, want Grizzly Bears", got)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustResolveStack(t, g)
	if got := len(g.Graveyard(1)); got != 2 {
		t.Fatalf("len(Graveyard(1)) after chapter II = %d, want 2", got)
	}
	mustPassTo(t, g, 7, model.StepPrecombatMain)
	mustResolveStack(t, g)

	if got := names(g, g.Permanents(0)); got[len(got)-1] != "Grizzly Bears" {
		t.Errorf("Permanents(0) after chapter III = %q, want the Grizzly Bears", got)
	}
}
