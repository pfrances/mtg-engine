package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestKorSacrificesAnotherCreatureToDrawAndPumpKlingonsAndWarriors checks "Whenever you attack, you may sacrifice another creature. If you do, draw a card,
// then Klingons and Warriors you control get +2/+2 until end of turn.": a Klingon, a Warrior, but not a Giant.
func TestKorSacrificesAnotherCreatureToDrawAndPumpKlingonsAndWarriors(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, threePlayers(permanentsNamed("Kor, Cause of Vengeance", "Grizzly Bears", "Ferocious Colonist", "Professional Face-Breaker", "Hill Giant")...))

	mustAttackPlayerOne(t, g, g.Permanents(0)[0])

	want := []string{"Kor, Cause of Vengeance", "Ferocious Colonist", "Professional Face-Breaker", "Hill Giant"}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1", got)
	}
	for name, want := range map[string][2]int{"Kor, Cause of Vengeance": {6, 6}, "Ferocious Colonist": {2, 3}, "Professional Face-Breaker": {4, 5}, "Hill Giant": {3, 3}} {
		if got := powerToughness(t, g, name); got != want {
			t.Errorf("%s is %v, want %v", name, got, want)
		}
	}
}

// TestKorDrawsNothingWithoutSacrificing checks "If you do": with no other creature, or declining, there is no card and no bonus.
func TestKorDrawsNothingWithoutSacrificing(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		others   []string
		declined []model.Action
	}{
		"no_other_creature": {},
		"declined":          {others: []string{"Grizzly Bears"}, declined: []model.Action{model.ActionSacrifice}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, decliner{declined: tc.declined}, threePlayers(permanentsNamed(append([]string{"Kor, Cause of Vengeance"}, tc.others...)...)...))

			mustAttackPlayerOne(t, g, g.Permanents(0)[0])

			if got := len(g.Permanents(0)); got != 1+len(tc.others) {
				t.Errorf("Permanents(0) = %q, want none sacrificed", names(g, g.Permanents(0)))
			}
			if got := len(g.Hand(0)); got != 0 {
				t.Errorf("player 0 has %d cards in hand, want 0", got)
			}
			if got, want := powerToughness(t, g, "Kor, Cause of Vengeance"), [2]int{4, 4}; got != want {
				t.Errorf("Kor is %v, want %v", got, want)
			}
		})
	}
}
