package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBlackWidowSeesAnOpponentsSecondCard checks "Menace" and "Whenever an opponent draws their second card each turn, put a +1/+1 counter on Black Widow and you draw
// a card.".
func TestBlackWidowSeesAnOpponentsSecondCard(t *testing.T) {
	t.Parallel()

	const widow = "Black Widow, Agile Avenger"
	s := opponentsTurn("Careful Study", []string{"Island"}, widow)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest")
	g := mustGameAt(t, s)

	mustOpponentCastAndResolve(t, g)

	if got := powerToughness(t, g, widow); got != [2]int{3, 3} {
		t.Errorf("power and toughness = %v, want [3 3]", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("your cards in hand = %d, want 1", got)
	}
	if !mustPermanentNamed(t, g, 0, widow).Keywords.Has(model.KeywordMenace) {
		t.Error("Black Widow has no menace")
	}
}

// TestBlackWidowIgnoresYourSecondCard checks "an opponent draws".
func TestBlackWidowIgnoresYourSecondCard(t *testing.T) {
	t.Parallel()

	const widow = "Black Widow, Agile Avenger"
	g := mustGameAt(t, mainPhase([]string{"Careful Study"}, with(lands("Island", 1), widow)...))

	mustCast(t, g, "Careful Study")
	mustResolveStack(t, g)

	if got := powerToughness(t, g, widow); got != [2]int{2, 2} {
		t.Errorf("power and toughness = %v, want [2 2]", got)
	}
}
