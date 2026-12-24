package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNegateCountersANoncreatureSpellOnly checks "Counter target noncreature spell.".
func TestNegateCountersANoncreatureSpellOnly(t *testing.T) {
	t.Parallel()

	tests := []struct {
		spell   string
		counter bool
	}{
		{spell: "Sol Ring", counter: true},
		{spell: "Grizzly Bears"},
	}
	for _, tc := range tests {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tc.spell, "Negate"}}, {Life: 20}},
				Battlefield: permanentsNamed("Forest", "Forest", "Island", "Island"),
			})
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			spell := g.Stack()[0]
			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(spell)}}})
			if (err == nil) != tc.counter {
				t.Fatalf("CastSpell(Negate) returned error %v, want cast %t", err, tc.counter)
			}
			mustResolveStack(t, g)

			var want []string
			if tc.counter {
				want = []string{tc.spell, "Negate"}
			}
			got := names(g, g.Graveyard(0))
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %q, want %q", got, want)
			}
		})
	}
}
