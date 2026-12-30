package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSteelOverseerPutsACounterOnEachArtifactCreatureOfItsController checks "{T}: Put a +1/+1 counter on each artifact creature you control.".
func TestSteelOverseerPutsACounterOnEachArtifactCreatureOfItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Steel Overseer", "Silver Myr", "Grizzly Bears", "Sol Ring"), theirs("Palladium Myr")...)...))

	mustActivateAndResolve(t, g, "Steel Overseer", 0)

	if !mustPermanentNamed(t, g, 0, "Steel Overseer").Tapped {
		t.Error("Steel Overseer is untapped, want it tapped for the cost")
	}

	for _, test := range []struct {
		player model.PlayerID
		name   string
		want   int
	}{{0, "Steel Overseer", 1}, {0, "Silver Myr", 1}, {0, "Grizzly Bears", 0}, {0, "Sol Ring", 0}, {1, "Palladium Myr", 0}} {
		if got := mustPermanentNamed(t, g, test.player, test.name).Counters.Of(model.CounterKindPlusOnePlusOne); got != test.want {
			t.Errorf("%s has %d +1/+1 counters, want %d", test.name, got, test.want)
		}
	}
}
