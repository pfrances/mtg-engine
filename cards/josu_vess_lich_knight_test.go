package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestJosuVessKickedCreatesEightZombieKnightsWithMenace checks "When Josu Vess enters, if he was kicked, create eight 2/2 black Zombie Knight creature tokens
// with menace.".
func TestJosuVessKickedCreatesEightZombieKnightsWithMenace(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		optional []int
		knights  int
	}{
		{"not kicked", nil, 0},
		{"kicked", []int{0}, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Josu Vess, Lich Knight"}, swamps(10)...))
			choices := engine.CastChoices{Optional: tc.optional}
			if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
				t.Fatalf("CastSpell(Josu Vess, optional %v) returned unexpected error: %v", tc.optional, err)
			}
			mustResolveStack(t, g)

			if got := countNamed(g, 0, "Zombie Knight Token"); got != tc.knights {
				t.Errorf("player 0 has %d Zombie Knight tokens, want %d", got, tc.knights)
			}
		})
	}
}

// TestJosuVessTokensHaveMenace checks the Zombie Knights' menace.
func TestJosuVessTokensHaveMenace(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Josu Vess, Lich Knight"}, swamps(10)...))
	choices := engine.CastChoices{Optional: []int{0}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(Josu Vess, kicked) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	knight := mustPermanentNamed(t, g, 0, "Zombie Knight Token")
	if !knight.Keywords.Has(model.KeywordMenace) || !knight.Subtypes.Has("Zombie") || !knight.Subtypes.Has("Knight") {
		t.Errorf("a token's keywords and subtypes = %v, %v, want menace, Zombie and Knight", knight.Keywords, knight.Subtypes)
	}
}
