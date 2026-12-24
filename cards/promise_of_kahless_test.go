package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// promiseStart has player 0 cast The Promise of Kahless with the creatures on the battlefield, a Klingon, a Warrior and a Bear card in their graveyard.
func promiseStart(creatures ...string) engine.Start {
	s := spellStart("The Promise of Kahless", []string{"Swamp", "Swamp", "Swamp", "Swamp", "Swamp"}, permanentsNamed(creatures...)...)
	s.Players[0].Graveyard = []string{"Cha'DIch Investigator", "Professional Face-Breaker", "Grizzly Bears"}
	return s
}

// TestThePromiseOfKahlessReturnsTheOtherKlingonsAndWarriors checks "You may sacrifice a Klingon or Warrior. If you do, return all other Klingon and Warrior creature
// cards from your graveyard to the battlefield.": the one sacrificed stays, and so does the Bear.
func TestThePromiseOfKahlessReturnsTheOtherKlingonsAndWarriors(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, promiseStart("Ferocious Colonist"))

	mustCastFromHandAndResolve(t, g)

	want := []string{"Cha'DIch Investigator", "Professional Face-Breaker"}
	got := names(g, g.Permanents(0))
	for _, name := range want {
		if !slices.Contains(got, name) {
			t.Errorf("Permanents(0) = %q, want %q among them", got, want)
		}
	}
	wantGraveyard := []string{"Grizzly Bears", "Ferocious Colonist", "The Promise of Kahless"}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, wantGraveyard) {
		t.Errorf("Graveyard(0) = %q, want %q", got, wantGraveyard)
	}
}

// TestThePromiseOfKahlessReturnsNothingWithoutSacrificing checks "If you do", with no Klingon or Warrior to sacrifice or declining.
func TestThePromiseOfKahlessReturnsNothingWithoutSacrificing(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		creature string
		declined []model.Action
	}{
		"no_klingon_or_warrior": {creature: "Hill Giant"},
		"declined":              {creature: "Ferocious Colonist", declined: []model.Action{model.ActionSacrifice}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, decliner{declined: tc.declined}, promiseStart(tc.creature))

			mustCastFromHandAndResolve(t, g)

			if got := len(g.Graveyard(0)); got != 4 {
				t.Errorf("Graveyard(0) = %q, want the three cards and the sorcery", names(g, g.Graveyard(0)))
			}
			if !slices.Contains(names(g, g.Permanents(0)), tc.creature) {
				t.Errorf("Permanents(0) = %q, want %s still there", names(g, g.Permanents(0)), tc.creature)
			}
		})
	}
}
