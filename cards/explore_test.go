package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestExploreLetsYouPlayAnAdditionalLandThisTurnAndDrawsACard checks "You may play an additional land this turn. Draw a card.".
func TestExploreLetsYouPlayAnAdditionalLandThisTurnAndDrawsACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island"), Hand: []string{"Explore", "Forest", "Forest", "Forest", "Forest"}},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}},
	})
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Explore) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	if got := len(g.Hand(0)); got != 5 {
		t.Errorf("Hand(0) holds %d cards, want 5: four Forests and the card drawn", got)
	}
	if got := landsPlayedThisTurn(g); got != 2 {
		t.Errorf("lands played this turn = %d, want 2", got)
	}
	for g.Turn() < 5 || g.Step() != model.StepPrecombatMain {
		mustPass(t, g, g.WaitsOn().Player)
	}
	if got := landsPlayedThisTurn(g); got != 1 {
		t.Errorf("lands played on the next turn of its controller = %d, want 1", got)
	}
}

// TestExploreCastOnAnotherPlayersTurnGivesThatPlayerNoAdditionalLand checks that the "You" of "You may play an additional land this turn" is Explore's controller (109.5):
// cast on another player's turn under Vedalken Orrery, it gives that player none.
func TestExploreCastOnAnotherPlayersTurnGivesThatPlayerNoAdditionalLand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Forest", "Forest"}, Library: engine.NewLibrary("Island")},
			{Life: 20, Hand: []string{"Explore"}, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Vedalken Orrery", Owner: 1, EnteredUnder: 1},
			{Card: "Forest", Owner: 1, EnteredUnder: 1},
			{Card: "Forest", Owner: 1, EnteredUnder: 1},
		},
	})
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Explore) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1)
	mustPass(t, g, 0)
	if len(g.Stack()) != 0 {
		t.Fatal("Explore didn't resolve")
	}

	if got := landsPlayedThisTurn(g); got != 1 {
		t.Errorf("lands played by the active player = %d, want 1", got)
	}
}
