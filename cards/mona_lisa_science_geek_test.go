package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMonaLisaAddsManaOfOneColorEqualToItsPower checks "{T}: Add X mana of any one color, where X is Mona Lisa's power.".
func TestMonaLisaAddsManaOfOneColorEqualToItsPower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Mona Lisa, Science Geek", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 2)}))

	if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Color: model.ColorBlue}); err != nil {
		t.Fatalf("TapForMana(0, Mona Lisa) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 3 {
		t.Errorf("Player(0).ManaPool[blue] = %d, want 3", got)
	}
}
