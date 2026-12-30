package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestDarksteelCitadelSurvivesTheDestructionOfArtifacts checks "Indestructible": it is an artifact Cleansing Nova destroys all of, and it stays.
func TestDarksteelCitadelSurvivesTheDestructionOfArtifacts(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Cleansing Nova"}, permanentsNamed("Darksteel Citadel", "Marble Diamond", "Plains", "Plains", "Plains", "Plains", "Plains")...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{1}}); err != nil {
		t.Fatalf("CastSpell(0, Cleansing Nova) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Darksteel Citadel"); got != 1 {
		t.Errorf("player 0 controls %d Darksteel Citadels, want 1", got)
	}
	if got := countNamed(g, 0, "Marble Diamond"); got != 0 {
		t.Errorf("player 0 controls %d Marble Diamonds, want the artifact destroyed", got)
	}
}

// TestDarksteelCitadelAddsColorlessMana checks "{T}: Add {C}.": it pays Sol Ring's {1}, and not Opt's {U}.
func TestDarksteelCitadelAddsColorlessMana(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]bool{"Sol Ring": true, "Opt": false} {
		g := mustGameAt(t, mainPhase([]string{card}, permanentsNamed("Darksteel Citadel")...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != want {
			t.Errorf("CastSpell(0, %s) returned error %v, want a cast spell: %t", card, err, want)
		}
	}
}
