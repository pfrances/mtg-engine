package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

const lumenClassFrigate = "Lumen-Class Frigate"

func activateStation(g *engine.Game, p engine.PlayerID, spacecraft engine.ObjectID, tapped ...engine.ObjectID) error {
	return g.ActivateAbility(p, spacecraft, 0, engine.CastChoices{Paid: tapped})
}

// TestRule702_184a_StationTapsAnotherCreatureForChargeCountersEqualToItsPower checks 702.184a, 602.2b, 302.6: tapping another untapped creature its controller controls,
// summoning sick or not, as the cost of the station ability puts as many charge counters on the Spacecraft as the creature's power as it resolves.
func TestRule702_184a_StationTapsAnotherCreatureForChargeCountersEqualToItsPower(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	frigate := engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 1)

	if err := activateStation(g, 0, frigate, bears); err != nil {
		t.Fatalf("ActivateAbility(0, Lumen-Class Frigate, station) returned unexpected error: %v", err)
	}
	if tapped, _ := g.IsTapped(bears); !tapped {
		t.Errorf("Grizzly Bears tapped = %t, want it tapped as the cost is paid", tapped)
	}
	if got := g.Counters(frigate, engine.CounterKindCharge); got != 0 {
		t.Errorf("charge counters before it resolves = %d, want 0", got)
	}
	mustResolveStack(t, g)

	if got := g.Counters(frigate, engine.CounterKindCharge); got != 3 {
		t.Errorf("charge counters = %d, want 3, the power of the 3/3 Grizzly Bears", got)
	}
}

// TestRule702_184a_StationIsActivatedAsASorceryWithAnotherUntappedCreatureYouControl checks 702.184a, 602.5d, 118.3: the Spacecraft can't itself be tapped for it,
// nor a tapped creature or a creature another player controls, and it is activated only as a sorcery.
func TestRule702_184a_StationIsActivatedAsASorceryWithAnotherUntappedCreatureYouControl(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	frigate := engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	tappedBears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Tap(g, tappedBears)
	opposing := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	for name, paid := range map[string][]engine.ObjectID{
		"nothing": nil, "the Spacecraft": {frigate}, "a tapped creature": {tappedBears}, "another player's creature": {opposing}, "two creatures": {bears, tappedBears},
	} {
		if err := activateStation(g, 0, frigate, paid...); !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("ActivateAbility(station) tapping %s error = %v, want %v", name, err, engine.ErrIllegalPaid)
		}
	}
	mustCastWithFloatingMana(t, g, 0, "Opt", engine.ColorBlue)
	if err := activateStation(g, 0, frigate, bears); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(station) with the stack not empty error = %v, want %v", err, engine.ErrCantActivateNow)
	}
}
