package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAetherGaleReturnsSixNonlandPermanents checks "Return six target nonland permanents to their owners' hands.": all six must be targeted (601.2c).
func TestAetherGaleReturnsSixNonlandPermanents(t *testing.T) {
	t.Parallel()

	theirs := opponents("Hill Giant", "Grizzly Bears", "Sol Ring", "Bad Moon", "Serra Angel", "Giant Spider")
	g := mustGameAt(t, mainPhase([]string{"Aether Gale"}, append(lands("Island", 5), theirs...)...))
	var targets []model.Target
	for _, id := range g.Permanents(1) {
		targets = append(targets, model.TargetObject(id))
	}

	gale := mustInHand(t, g, "Aether Gale")
	if err := g.CastSpell(0, gale, engine.CastChoices{Targets: [][]model.Target{targets[:5]}}); err == nil {
		t.Fatalf("CastSpell(0, Aether Gale, five targets) returned no error, want it refused")
	}
	mustCast(t, g, "Aether Gale", targets...)
	mustResolveStack(t, g)

	if got := len(g.Hand(1)); got != 6 {
		t.Errorf("len(Hand(1)) = %d, want 6", got)
	}
}
