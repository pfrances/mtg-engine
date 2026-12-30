package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestSpellDestroysAllOtherCreaturesIfXIsFiveOrMore checks "Create X ... creature tokens. If X is 5 or more, destroy all other creatures.", each spell naming its tokens:
// everyone's creatures but the tokens just made, and no other permanent; "You gain X life." of White Sun's Twilight.
func TestSpellDestroysAllOtherCreaturesIfXIsFiveOrMore(t *testing.T) {
	t.Parallel()

	for _, spell := range []struct {
		name, token string
		gainsX      int
	}{
		{name: "Martial Coup", token: "Soldier Token"},
		{name: "White Sun's Twilight", token: "Phyrexian Mite Token", gainsX: 1},
	} {
		for _, tc := range []struct {
			name         string
			x            int
			mine, theirs []string
		}{
			{name: "x_of_four", x: 4, mine: []string{"Grizzly Bears", "Sol Ring"}, theirs: []string{"Hill Giant"}},
			{name: "x_of_five", x: 5, mine: []string{"Sol Ring"}},
		} {
			t.Run(spell.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				battlefield := append(lands("Plains", tc.x+2), permanentsNamed("Grizzly Bears", "Sol Ring")...)
				g := mustGameAt(t, mainPhase([]string{spell.name}, append(battlefield, opponents("Hill Giant")...)...))

				if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: tc.x}); err != nil {
					t.Fatalf("CastSpell(0, %s, {X: %d}) returned unexpected error: %v", spell.name, tc.x, err)
				}
				mustResolveStack(t, g)

				mine := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n == "Plains" || n == spell.token })
				slices.Sort(mine)
				if !slices.Equal(mine, tc.mine) {
					t.Errorf("player 0 keeps %q beside the tokens, want %q", mine, tc.mine)
				}
				if got := names(g, g.Permanents(1)); !slices.Equal(got, tc.theirs) {
					t.Errorf("player 1 keeps %q, want %q", got, tc.theirs)
				}
				if got := countNamed(g, 0, spell.token); got != tc.x {
					t.Errorf("player 0 has %d %s, want %d", got, spell.token, tc.x)
				}
				if got, want := mustPlayer(t, g, 0).Life, 20+spell.gainsX*tc.x; got != want {
					t.Errorf("Player(0).Life = %d, want %d", got, want)
				}
			})
		}
	}
}
