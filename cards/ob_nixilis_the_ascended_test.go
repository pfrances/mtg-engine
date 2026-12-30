package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// obNixilisStart is a three-player start in which player 0 holds Ob Nixilis with the Plains to cast her, and player 1 has a creature, tapped or not.
func obNixilisStart(tapped bool) engine.Start {
	giant := engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1, Tapped: tapped}
	s := threePlayers(with([]engine.Permanent{giant}, "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Hand = []string{"Ob Nixilis, the Ascended"}
	return s
}

// TestObNixilisMakesAnAngelAtAnEndStepOfATurnItsControllerGainedLife checks "destroy all tapped creatures your opponents control. You gain 1 life for each
// creature destroyed this way." and "At the beginning of each end step, if you gained life this turn, create a 4/4 white Angel creature token".
func TestObNixilisMakesAnAngelAtAnEndStepOfATurnItsControllerGainedLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, obNixilisStart(true))
	mustCastAndResolve(t, g, "Ob Nixilis, the Ascended")

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("Player(0).Life = %d, want 21", got)
	}
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Angel Token"); got != 1 {
		t.Errorf("player 0 controls %d Angel tokens, want 1", got)
	}
	mustPassTo(t, g, 4, model.StepEnd)
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Angel Token"); got != 1 {
		t.Errorf("player 0 controls %d Angel tokens after the next turn, in which they gained none, want 1", got)
	}
}

// TestObNixilisMakesNoAngelWithoutLifeGained checks "if you gained life this turn", and that an untapped creature isn't destroyed.
func TestObNixilisMakesNoAngelWithoutLifeGained(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, obNixilisStart(false))
	mustCastAndResolve(t, g, "Ob Nixilis, the Ascended")
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := [2]int{countNamed(g, 1, "Hill Giant"), countNamed(g, 0, "Angel Token")}; got != [2]int{1, 0} {
		t.Errorf("Hill Giants of player 1 and Angel tokens = %v, want [1 0]", got)
	}
}
