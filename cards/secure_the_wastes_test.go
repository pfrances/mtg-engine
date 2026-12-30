package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSecureTheWastesCreatesXWarriors checks "Create X 1/1 white Warrior creature tokens.", none for an X of 0, cast at instant speed.
func TestSecureTheWastesCreatesXWarriors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		x    int
	}{
		{name: "x_of_zero"},
		{name: "x_of_three", x: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Secure the Wastes"}, lands("Plains", tc.x+1)...)
			s.Step = model.StepUpkeep
			g := mustGameAt(t, s)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: tc.x}); err != nil {
				t.Fatalf("CastSpell(0, Secure the Wastes, {X: %d}) returned unexpected error: %v", tc.x, err)
			}
			mustResolveStack(t, g)

			if got := countNamed(g, 0, "Warrior Token"); got != tc.x {
				t.Errorf("player 0 has %d Warrior tokens, want %d", got, tc.x)
			}
		})
	}
}
