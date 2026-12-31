package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPathOfDiscoveryHasEachCreatureOfYoursExplore checks "Whenever a creature you control enters, it explores.".
func TestPathOfDiscoveryHasEachCreatureOfYoursExplore(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		top      string
		hand     []string
		counters int
	}{{"Forest", []string{"Forest"}, 0}, {"Opt", nil, 1}} {
		s := mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Path of Discovery", "Forest", "Forest")...)
		s.Players[0].Library = engine.NewLibrary("Island", c.top)
		g := mustGameAt(t, s)

		mustCastFromHandAndResolve(t, g)

		if got := names(g, g.Hand(0)); !slices.Equal(got, c.hand) {
			t.Errorf("with %s on top: Hand(0) = %q, want %q", c.top, got, c.hand)
		}
		if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != c.counters {
			t.Errorf("with %s on top: +1/+1 counters = %d, want %d", c.top, got, c.counters)
		}
	}
}

// TestPathOfDiscoveryIgnoresAnOpponentsCreature checks "a creature you control".
func TestPathOfDiscoveryIgnoresAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Grizzly Bears", []string{"Forest", "Forest"}, "Path of Discovery"))

	mustOpponentCastAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 1, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 || len(g.Library(0)) != 6 {
		t.Errorf("+1/+1 counters = %d with %d cards in your library, want no exploring", got, len(g.Library(0)))
	}
}
