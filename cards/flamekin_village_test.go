package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFlamekinVillageRevealsAnElemental checks "As this land enters, you may reveal an Elemental card from your hand. If you don't, this land enters tapped.".
func TestFlamekinVillageRevealsAnElemental(t *testing.T) {
	t.Parallel()

	for card, tapped := range map[string]bool{"Gigastorm Titan": false, "Grizzly Bears": true} {
		g := mustGameAt(t, mainPhase([]string{"Flamekin Village", card}))

		played, err := g.PlayLand(0, mustInHand(t, g, "Flamekin Village"))
		if err != nil {
			t.Fatalf("PlayLand(0, Flamekin Village) returned unexpected error: %v", err)
		}

		if got := mustPermanent(t, g, played).Tapped; got != tapped {
			t.Errorf("with %s, Flamekin Village entered tapped = %t, want %t", card, got, tapped)
		}
	}
}

// TestFlamekinVillageGivesHaste checks "{R}, {T}: Target creature gains haste until end of turn.".
func TestFlamekinVillageGivesHaste(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Flamekin Village", "Mountain", "Grizzly Bears")...))
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustActivate(t, g, "Flamekin Village", 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}})
	mustResolveStack(t, g)

	if !mustObject(t, g, bears).Keywords.Has(model.KeywordHaste) {
		t.Errorf("Grizzly Bears has no haste")
	}
}
