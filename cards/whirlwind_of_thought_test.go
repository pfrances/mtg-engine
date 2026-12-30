package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestWhirlwindOfThoughtDrawsForYourNoncreatureSpells checks "Whenever you cast a noncreature spell, draw a card.".
func TestWhirlwindOfThoughtDrawsForYourNoncreatureSpells(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, spell string
		drawn       int
	}{
		{name: "an_artifact_spell", spell: "Sol Ring", drawn: 1},
		{name: "a_creature_spell", spell: "Llanowar Elves"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.spell}, permanentsNamed("Whirlwind of Thought", "Forest")...))

			mustCastAndResolve(t, g, tc.spell)

			if got := handSize(g); got != tc.drawn {
				t.Errorf("player 0 holds %d cards after %s, want %d", got, tc.spell, tc.drawn)
			}
		})
	}

	t.Run("an_opponents_noncreature_spell", func(t *testing.T) {
		t.Parallel()

		s := opponentsTurn("Sol Ring", []string{"Forest"}, "Whirlwind of Thought")
		g := mustGameAt(t, s)

		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1, Sol Ring) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := handSize(g); got != 0 {
			t.Errorf("player 0 holds %d cards after an opponent's spell, want 0", got)
		}
	})
}
