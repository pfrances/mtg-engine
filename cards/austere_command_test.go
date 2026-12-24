package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAustereCommandDestroysWhatItsTwoModesName checks "Choose two — Destroy all artifacts. Destroy all enchantments. Destroy all creatures with mana value 3 or less.
// Destroy all creatures with mana value 4 or greater." (700.2): everyone's, and only what the chosen modes name.
func TestAustereCommandDestroysWhatItsTwoModesName(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		modes []int
		left  []string
	}{
		{modes: []int{0, 1}, left: []string{"Grizzly Bears", "Boggart Brute", "Hill Giant"}},
		{modes: []int{2, 3}, left: []string{"Sol Ring", "Glorious Anthem"}},
		{modes: []int{0, 2}, left: []string{"Glorious Anthem", "Hill Giant"}},
		{modes: []int{1, 3}, left: []string{"Sol Ring", "Grizzly Bears", "Boggart Brute"}},
	} {
		s := engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Austere Command"}}, {Life: 20}},
			Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Plains"}}, 6),
				engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1},
				engine.Permanent{Card: "Glorious Anthem", Owner: 1, EnteredUnder: 1},
				engine.Permanent{Card: "Grizzly Bears"},
				engine.Permanent{Card: "Boggart Brute"},
				engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
			),
		}
		g := mustGameAt(t, s)

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: test.modes}); err != nil {
			t.Fatalf("CastSpell(0, Austere Command, modes %v) returned unexpected error: %v", test.modes, err)
		}
		mustResolveStack(t, g)

		var left []string
		for _, name := range append(names(g, g.Permanents(0)), names(g, g.Permanents(1))...) {
			if name != "Plains" {
				left = append(left, name)
			}
		}
		slices.Sort(left)
		slices.Sort(test.left)
		if !slices.Equal(left, test.left) {
			t.Errorf("modes %v leave %q, want %q", test.modes, left, test.left)
		}
	}
}
