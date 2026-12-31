package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWojekInvestigatorInvestigatesOnceForEachOpponentWithMoreCards checks "At the beginning of your upkeep, investigate once for each opponent who has more cards in
// hand than you.": player 0 holds one card; players 1 and 3 hold two, player 2 one.
func TestWojekInvestigatorInvestigatesOnceForEachOpponentWithMoreCards(t *testing.T) {
	t.Parallel()

	two := []string{"Forest", "Forest"}
	g := mustGameAt(t, engine.Start{
		Turn: 5, Step: model.StepUntap,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary("Island")},
			{Life: 20, Hand: two}, {Life: 20, Hand: []string{"Forest"}}, {Life: 20, Hand: two},
		},
		Battlefield: []engine.Permanent{{Card: "Wojek Investigator"}},
	})

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Clue Token"); got != 2 {
		t.Errorf("Clue Tokens = %d, want 2", got)
	}
}
