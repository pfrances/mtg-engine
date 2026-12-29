package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCarrionFeederCantBlock checks "This creature can't block.".
func TestCarrionFeederCantBlock(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Hill Giant"}, []string{"Carrion Feeder", "Grizzly Bears"}) // the Bears can, so the player is asked

	if err := g.DeclareBlockers(1, []engine.Block{{Blocker: blockers[0], Attacker: attackers[0]}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(Carrion Feeder) = %v, want %v", err, engine.ErrCantBlock)
	}
}

// TestCarrionFeederGetsACounterForTheCreatureItsControllerSacrifices checks "Sacrifice a creature: Put a +1/+1 counter on this creature.": no creature of an
// opponent's, and no land.
func TestCarrionFeederGetsACounterForTheCreatureItsControllerSacrifices(t *testing.T) {
	t.Parallel()

	start := mainPhase(nil, with(theirs("Hill Giant"), "Carrion Feeder", "Grizzly Bears", "Swamp")...)
	g := mustGameAt(t, start)

	mustActivate(t, g, "Carrion Feeder", 1, sacrificing(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Carrion Feeder").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Carrion Feeder has %d +1/+1 counters, want 1", got)
	}

	for _, tc := range []struct {
		player model.PlayerID
		name   string
	}{
		{0, "Swamp"},
		{1, "Hill Giant"},
	} {
		g := mustGameAt(t, start)
		feeder := mustPermanentNamed(t, g, 0, "Carrion Feeder").ID

		if err := g.ActivateAbility(0, feeder, 1, sacrificing(mustPermanentNamed(t, g, tc.player, tc.name).ID)); err == nil {
			t.Errorf("ActivateAbility(sacrificing player %d's %s) returned no error, want one", tc.player, tc.name)
		}
	}
}

// TestCarrionFeederSacrificesItself checks "a creature", not "another".
func TestCarrionFeederSacrificesItself(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Carrion Feeder")...))

	mustActivate(t, g, "Carrion Feeder", 1, sacrificing(mustPermanentNamed(t, g, 0, "Carrion Feeder").ID))
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Carrion Feeder"}) {
		t.Errorf("Graveyard(0) = %q, want Carrion Feeder", got)
	}
}
