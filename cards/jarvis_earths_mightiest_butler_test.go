package cards_test

import (
	"testing"
)

// TestJarvisDrawsForAHeroSpellYouCast checks "Whenever you cast a Hero spell, draw a card.": another spell draws nothing.
func TestJarvisDrawsForAHeroSpellYouCast(t *testing.T) {
	t.Parallel()

	for spell, want := range map[string]int{"Patriot, Shield Wielder": 1, "Grizzly Bears": 0} {
		g := mustGameAt(t, mainPhase([]string{spell}, with(lands("Plains", 1), "Jarvis, Earth's Mightiest Butler", "Forest")...))

		mustCast(t, g, spell)
		mustResolveStack(t, g)

		if got := handSize(g); got != want {
			t.Errorf("after %s, cards in hand = %d, want %d", spell, got, want)
		}
	}
}

// TestJarvisSeesNoHeroSpellOfAnOpponents checks the "you cast".
func TestJarvisSeesNoHeroSpellOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Patriot, Shield Wielder", []string{"Plains", "Plains"}, "Jarvis, Earth's Mightiest Butler"))

	mustOpponentCastAndResolve(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("cards in hand = %d, want 0", got)
	}
}
