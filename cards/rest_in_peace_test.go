package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRestInPeaceExilesGraveyardsAndWhatWouldGoToOne checks 614.1a: entering, Rest in Peace exiles each graveyard, and a card discarded afterwards is exiled.
func TestRestInPeaceExilesGraveyardsAndWhatWouldGoToOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Rest in Peace", "Thrill of Possibility", "Forest"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Graveyard: []string{"Island"}, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Mountain"}, {Card: "Mountain"}},
	})

	mustCastFromHandAndResolve(t, g)

	if len(g.Graveyard(1)) != 0 {
		t.Errorf("Graveyard(1) = %q, want it exiled", names(g, g.Graveyard(1)))
	}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[1]}}); err != nil {
		t.Fatalf("CastSpell(0, Thrill of Possibility) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); len(g.Graveyard(0)) != 0 || !slices.Contains(got, "Forest") || !slices.Contains(got, "Thrill of Possibility") {
		t.Errorf("Graveyard(0) = %q, Exile() = %q, want Forest and Thrill of Possibility exiled", names(g, g.Graveyard(0)), got)
	}
}
