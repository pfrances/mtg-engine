package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

const valeria = "Valeria Richards, Precocious"

// TestValeriaMakesNoncreatureSpellsCheaper checks "Noncreature spells you cast cost {1} less to cast.".
func TestValeriaMakesNoncreatureSpellsCheaper(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mind Stone"}, with(lands("Island", 1), valeria)...))
	mustCastFromHandAndResolve(t, g)

	g = mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(lands("Forest", 1), valeria)...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("a creature spell cost less")
	}
}

// TestValeriaDrawsForYourFirstNoncreatureSpellEachTurn checks "Whenever you cast your first noncreature spell each turn, draw a card.".
func TestValeriaDrawsForYourFirstNoncreatureSpellEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears", "Opt", "Opt"}, with(lands("Island", 3), valeria, "Forest", "Forest")...))

	mustCastNamed(t, g, mustInHand(t, g, "Grizzly Bears"))
	for _, want := range []int{3, 3} { // the first Opt draws with Valeria, the second alone
		mustCastNamed(t, g, mustInHand(t, g, "Opt"))
		if got := handSize(g); got != want {
			t.Errorf("cards in hand = %d, want %d", got, want)
		}
	}
}

// TestValeriaIgnoresAnOpponentsSpells checks "you cast", for the cost and for the card drawn.
func TestValeriaIgnoresAnOpponentsSpells(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Mind Stone", []string{"Island"}, valeria))
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("an opponent's spell cost less")
	}

	g = mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, valeria))
	mustOpponentCastAndResolve(t, g)
	if got := handSize(g); got != 0 {
		t.Errorf("cards in hand = %d, want 0", got)
	}
}
