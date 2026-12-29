package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// linvalaStart is a three-player start in which player 0 holds Linvala with the Plains to cast her, players 1 and 2 at the life given, with the permanents.
func linvalaStart(life1, life2 int, permanents ...engine.Permanent) engine.Start {
	s := threePlayers(with(permanents, "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Linvala, the Preserver"}
	s.Players[1].Life, s.Players[2].Life = life1, life2
	return s
}

// TestLinvalaGainsFiveLifeAndMakesAnAngelAsSheEntersBehindAnOpponent checks "When Linvala enters, if an opponent has more life than you, you gain 5
// life." and "if an opponent controls more creatures than you, create a 3/3 white Angel creature token with flying.": one opponent is enough.
func TestLinvalaGainsFiveLifeAndMakesAnAngelAsSheEntersBehindAnOpponent(t *testing.T) {
	t.Parallel()

	hill := engine.Permanent{Card: "Hill Giant", Owner: 2, EnteredUnder: 2}
	bears := engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2}
	g := mustGameAt(t, linvalaStart(10, 30, hill, bears))

	mustCastAndResolve(t, g, "Linvala, the Preserver")

	if got := mustPlayer(t, g, 0).Life; got != 25 {
		t.Errorf("Player(0).Life = %d, want 25", got)
	}
	angel := mustPermanentNamed(t, g, 0, "Angel Token")
	if got := [2]int{angel.Power, angel.Toughness}; got != [2]int{3, 3} || !angel.Keywords.Has(model.KeywordFlying) {
		t.Errorf("the Angel is %v with %v, want a 3/3 with flying", got, angel.Keywords)
	}
}

// TestLinvalaDoesNothingUnlessAnOpponentHasMore checks "more": neither equal life nor as many creatures as yours, whatever other permanents an opponent controls.
func TestLinvalaDoesNothingUnlessAnOpponentHasMore(t *testing.T) {
	t.Parallel()

	bears := engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}
	forest := engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1}
	g := mustGameAt(t, linvalaStart(20, 10, bears, forest, forest, forest, forest, forest, forest, forest, forest))

	mustCastAndResolve(t, g, "Linvala, the Preserver") // Linvala herself is player 0's one creature, as Grizzly Bears is player 1's

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
	if got := countNamed(g, 0, "Angel Token"); got != 0 {
		t.Errorf("player 0 controls %d Angel tokens, want none", got)
	}
}
