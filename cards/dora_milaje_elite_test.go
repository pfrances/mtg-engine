package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDoraMilajeEliteCreatesAVibraniumTokenWhileBehindOnLands checks "When this creature enters, if an opponent controls more lands than you, create a tapped Vibranium token.".
func TestDoraMilajeEliteCreatesAVibraniumTokenWhileBehindOnLands(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		theirs []string
		tokens int
	}{
		{name: "they_have_more", theirs: []string{"Forest", "Forest", "Forest"}, tokens: 1},
		{name: "as_many", theirs: []string{"Forest", "Forest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{"Dora Milaje Elite"}, append(permanentsNamed("Plains", "Plains"), opponents(tc.theirs...)...)...))

			mustCast(t, g, "Dora Milaje Elite")
			mustResolveStack(t, g)

			if got := countNamed(g, 0, "Vibranium Token"); got != tc.tokens {
				t.Errorf("Vibranium tokens = %d, want %d", got, tc.tokens)
			}
		})
	}
}

// TestDoraMilajeEliteSacrificedMakesYourLegendsIndestructible checks "Sacrifice this creature: Legendary permanents you control gain indestructible until end of turn.".
func TestDoraMilajeEliteSacrificedMakesYourLegendsIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append([]engine.Permanent{{Card: "Dora Milaje Elite"}, {Card: "T'Challa, the Black Panther"}, {Card: "Grizzly Bears"}},
		opponents("Nakia, Wakandan Operative")...)...))

	mustActivateAndResolve(t, g, "Dora Milaje Elite", 1)

	for _, tc := range []struct {
		player model.PlayerID
		name   string
		want   bool
	}{
		{name: "T'Challa, the Black Panther", want: true},
		{name: "Grizzly Bears"},
		{player: 1, name: "Nakia, Wakandan Operative"},
	} {
		if got := mustPermanentNamed(t, g, tc.player, tc.name).Keywords.Has(model.KeywordIndestructible); got != tc.want {
			t.Errorf("%s indestructible = %t, want %t", tc.name, got, tc.want)
		}
	}
}
