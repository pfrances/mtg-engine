package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// defyDeathGame casts Defy Death at the creature card of player 0's graveyard of that name.
func defyDeathGame(t *testing.T, card string) *engine.Game {
	t.Helper()

	s := mainPhase([]string{"Defy Death"}, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Graveyard = []string{card}
	g := mustGameAt(t, s)

	mustCast(t, g, "Defy Death", model.TargetObject(g.Graveyard(0)[0]))
	mustResolveStack(t, g)
	return g
}

// TestDefyDeathReturnsAnAngelWithTwoCounters checks "Return target creature card from your graveyard to the battlefield. If it's an Angel, put two +1/+1
// counters on it.".
func TestDefyDeathReturnsAnAngelWithTwoCounters(t *testing.T) {
	t.Parallel()

	g := defyDeathGame(t, "Segovian Angel")

	if got := mustPermanentNamed(t, g, 0, "Segovian Angel").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Segovian Angel has %d +1/+1 counters, want 2", got)
	}
}

// TestDefyDeathReturnsAnotherCreatureWithNoCounter checks "If it's an Angel".
func TestDefyDeathReturnsAnotherCreatureWithNoCounter(t *testing.T) {
	t.Parallel()

	g := defyDeathGame(t, "Grizzly Bears")

	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Grizzly Bears has %d +1/+1 counters, want none", got)
	}
}

// TestDefyDeathTargetsCreatureCardsOfYourGraveyardOnly checks "creature card from your graveyard".
func TestDefyDeathTargetsCreatureCardsOfYourGraveyardOnly(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Defy Death"}, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains")...)
	s.Players[0].Graveyard = []string{"Grizzly Bears", "Opt"}
	s.Players[1].Graveyard = []string{"Segovian Angel"}
	g := mustGameAt(t, s)

	got := targetNames(g, mustInHand(t, g, "Defy Death"))

	if len(got) != 1 || got[0] != "Grizzly Bears" {
		t.Errorf("targets = %q, want your Grizzly Bears alone", got)
	}
}
