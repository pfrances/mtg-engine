package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mainPhase is player 0's main phase with the permanents and the cards in their hand, and a library of a Forest and an Island for each player.
func mainPhase(hand []string, permanents ...engine.Permanent) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand, Library: engine.NewLibrary("Forest", "Island", "Forest", "Island", "Forest", "Island")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: permanents,
	}
}

// with returns the permanents of player 0 of the names, then the other ones.
func with(others []engine.Permanent, names ...string) []engine.Permanent {
	return append(permanentsNamed(names...), others...)
}

// forests returns n Forests of player 0.
func forests(n int) []engine.Permanent {
	out := make([]engine.Permanent, n)
	for i := range out {
		out[i] = engine.Permanent{Card: "Forest"}
	}
	return out
}

// handSize is the number of cards in player 0's hand.
func handSize(g *engine.Game) int { return len(g.Hand(0)) }

// mustCastAndCount casts the first card of player 0's hand, resolves it, and returns how many cards they hold after it.
func mustCastAndCount(t *testing.T, g *engine.Game) int {
	t.Helper()

	mustCastFromHandAndResolve(t, g)
	return handSize(g)
}

// opponentsTurn is player 1's main phase with the card in their hand and the lands to pay with, and player 0 with the permanents and an empty hand.
func opponentsTurn(card string, lands []string, permanents ...string) engine.Start {
	s := mainPhase(nil, append(permanentsNamed(permanents...), opponents(lands...)...)...)
	s.Active = 1
	s.Players[1].Hand = []string{card}
	return s
}

// mustOpponentCastAndResolve has player 1 cast the card of their hand, paying with the lands they control, and everyone pass until the stack is empty.
func mustOpponentCastAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, %s) returned unexpected error: %v", mustObject(t, g, g.Hand(1)[0]).Name, err)
	}
	mustResolveStack(t, g)
}
