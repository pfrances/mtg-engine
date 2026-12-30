package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSulfuricVortexDealsTwoDamageToEachPlayerAtTheirUpkeep checks "At the beginning of each player's upkeep, this enchantment deals 2 damage to that player.".
func TestSulfuricVortexDealsTwoDamageToEachPlayerAtTheirUpkeep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Sulfuric Vortex")...))

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if got := lifeOfEach(g); got[0] != 18 || got[1] != 18 {
		t.Errorf("life after each player's upkeep = %v, want 18 and 18", got)
	}
}

// TestSulfuricVortexMakesEveryGainNoLifeGain checks "If a player would gain life, that player gains no life instead.": no life gain event, so nothing triggers
// on it, not even "for the first time each turn" (119.9, 119.10), and no other replacement adds to it (Angel of Vitality).
func TestSulfuricVortexMakesEveryGainNoLifeGain(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(forests(2), "Sulfuric Vortex", "Dazzling Angel", "Exemplar of Light", "Angel of Vitality")...))
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("life = %d, want 20", got)
	}
	if got := powerToughness(t, g, "Exemplar of Light"); got != [2]int{3, 3} {
		t.Errorf("Exemplar of Light = %v, want 3/3: no life was gained", got)
	}
	if got := len(g.Library(0)); got != library {
		t.Errorf("library = %d cards, want %d", got, library)
	}
}
