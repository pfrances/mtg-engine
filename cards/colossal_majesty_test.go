package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestColossalMajestyDrawsInYourUpkeepWithACreatureWithPower4OrGreater checks "At the beginning of your upkeep, if you control a creature with power 4 or greater, draw a card.".
func TestColossalMajestyDrawsInYourUpkeepWithACreatureWithPower4OrGreater(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		permanents []engine.Permanent
		want       int
	}{
		"yours":         {permanentsNamed("Colossal Majesty", "Colossal Dreadmaw"), 1},
		"an opponent's": {with(opponents("Colossal Dreadmaw"), "Colossal Majesty"), 0},
	} {
		s := mainPhase(nil, c.permanents...)
		s.Step = model.StepUpkeep
		g := mustGameAt(t, s)
		mustPass(t, g, 0)
		mustResolveStack(t, g)

		if got := handSize(g); got != c.want {
			t.Errorf("%s: hand after the upkeep = %d cards, want %d", name, got, c.want)
		}
	}
}
