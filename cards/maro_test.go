package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestMaroIsAsBigAsItsControllersHand checks "Maro's power and toughness are each equal to the number of cards in your hand.", as cards leave the hand and come into it
// (611.3a), and that an opponent's hand counts for nothing.
func TestMaroIsAsBigAsItsControllersHand(t *testing.T) {
	t.Parallel()

	start := mainPhase([]string{"Forest", "Island", "Swamp"}, permanentsNamed("Maro")...)
	start.Players[1].Hand = []string{"Forest", "Forest", "Forest", "Forest", "Forest"}
	g := mustGameAt(t, start)
	if got := powerToughness(t, g, "Maro"); got != [2]int{3, 3} {
		t.Fatalf("Maro with three cards in hand = %v, want 3/3", got)
	}

	mustPlayLandAndResolve(t, g)

	if got := powerToughness(t, g, "Maro"); got != [2]int{2, 2} {
		t.Errorf("Maro with two cards in hand = %v, want 2/2", got)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	if got := powerToughness(t, g, "Maro"); got != [2]int{3, 3} {
		t.Errorf("Maro after its controller drew = %v, want 3/3", got)
	}
}

// TestMaroDiesAsTheLastCardLeavesItsControllersHand checks that state-based actions see the toughness of 0 (704.5f).
func TestMaroDiesAsTheLastCardLeavesItsControllersHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Forest"}, permanentsNamed("Maro")...))

	mustPlayLandAndResolve(t, g)

	if got := countNamed(g, 0, "Maro"); got != 0 {
		t.Errorf("Maro with an empty hand = %d on the battlefield, want none", got)
	}
}

// TestMaroShrinksAsCardsGoFromTheHandToTheStackAndTheLibrary checks that a card leaving the hand for a zone no permanent reads counts too: Brainstorm is cast, draws three
// and puts two back.
func TestMaroShrinksAsCardsGoFromTheHandToTheStackAndTheLibrary(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Brainstorm", "Forest"}, permanentsNamed("Maro", "Island")...))

	mustCast(t, g, "Brainstorm")
	if got := powerToughness(t, g, "Maro"); got != [2]int{1, 1} {
		t.Fatalf("Maro with one card in hand = %v, want 1/1", got)
	}
	mustResolveStack(t, g)

	if got := powerToughness(t, g, "Maro"); got != [2]int{2, 2} {
		t.Errorf("Maro with two cards in hand = %v, want 2/2", got)
	}
}
