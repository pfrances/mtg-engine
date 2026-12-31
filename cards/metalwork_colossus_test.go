package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestMetalworkColossusCostsLessByYourNoncreatureArtifacts checks "This spell costs {X} less to cast, where X is the total mana value of noncreature artifacts
// you control.": two Hero's Blades (mana value 2 each) take it to seven, an artifact creature and an opponent's artifacts take nothing.
func TestMetalworkColossusCostsLessByYourNoncreatureArtifacts(t *testing.T) {
	t.Parallel()

	blades := func() []engine.Permanent { return permanentsNamed("Hero's Blade", "Hero's Blade") }
	for name, c := range map[string]struct {
		artifacts []engine.Permanent
		lands     int
		cast      bool
	}{
		"two blades":                 {blades(), 7, true},
		"two blades, one land short": {blades(), 6, false},
		"and an artifact creature":   {append(blades(), permanentsNamed("Steel Hellkite")...), 6, false},
		"an opponent's blades":       {theirs("Hero's Blade", "Hero's Blade"), 7, false},
	} {
		g := mustGameAt(t, mainPhase([]string{"Metalwork Colossus"}, append(c.artifacts, lands("Forest", c.lands)...)...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != c.cast {
			t.Errorf("%s: cast = %t (%v), want %t", name, got, err, c.cast)
		}
	}
}

// TestMetalworkColossusReturnsFromYourGraveyardForTwoArtifacts checks "Sacrifice two artifacts: Return this card from your graveyard to your hand.".
func TestMetalworkColossusReturnsFromYourGraveyardForTwoArtifacts(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Hero's Blade", "Hero's Blade")...)
	s.Players[0].Graveyard = []string{"Metalwork Colossus"}
	g := mustGameAt(t, s)

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 0, engine.CastChoices{Paid: g.Permanents(0)}); err != nil {
		t.Fatalf("ActivateAbility(0, Metalwork Colossus) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := [3]int{len(g.Hand(0)), countNamed(g, 0, "Hero's Blade"), len(g.Graveyard(0))}, [3]int{1, 0, 2}; got != want {
		t.Errorf("cards in hand, Blades and cards in the graveyard = %v, want %v", got, want)
	}
}

// TestMetalworkColossusTakesTwoArtifactsToReturn checks "two artifacts": neither one, nor one with another permanent.
func TestMetalworkColossusTakesTwoArtifactsToReturn(t *testing.T) {
	t.Parallel()

	for _, permanents := range [][]string{{"Hero's Blade"}, {"Hero's Blade", "Grizzly Bears"}} {
		s := mainPhase(nil, permanentsNamed(permanents...)...)
		s.Players[0].Graveyard = []string{"Metalwork Colossus"}
		g := mustGameAt(t, s)

		if err := g.ActivateAbility(0, g.Graveyard(0)[0], 0, engine.CastChoices{Paid: g.Permanents(0)}); err == nil {
			t.Errorf("ActivateAbility sacrificing %q returned no error", permanents)
		}
	}
}
