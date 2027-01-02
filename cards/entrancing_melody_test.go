package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEntrancingMelodyGainsControlOfACreatureOfManaValueX checks "Gain control of target creature with mana value X.", which lasts for the rest of the game (611.2a).
func TestEntrancingMelodyGainsControlOfACreatureOfManaValueX(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Entrancing Melody"}, append(lands("Island", 4), opponents("Hill Giant", "Grizzly Bears")...)...))
	giant, bears := g.Permanents(1)[0], g.Permanents(1)[1]

	melody := mustInHand(t, g, "Entrancing Melody")
	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(giant)}}, X: 2}
	if err := g.CastSpell(0, melody, choices); err == nil {
		t.Fatalf("CastSpell(0, Entrancing Melody, X 2, Hill Giant) returned no error, want it refused")
	}
	choices.Targets[0][0] = model.TargetObject(bears)
	if err := g.CastSpell(0, melody, choices); err != nil {
		t.Fatalf("CastSpell(0, Entrancing Melody, X 2, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)

	if got := mustPermanent(t, g, bears).Controller; got != 0 {
		t.Errorf("Grizzly Bears' controller = %d, want 0", got)
	}
}
