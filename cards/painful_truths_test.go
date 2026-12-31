package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestPainfulTruthsDrawsAndLosesForEachColorOfManaSpent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		lands []string
		want  int
	}{
		{"one color", []string{"Swamp", "Swamp", "Swamp"}, 1},
		{"three colors", []string{"Swamp", "Mountain", "Forest"}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Hand: []string{"Painful Truths"}, Library: engine.NewLibrary("Forest", "Forest", "Forest", "Forest")},
					{Life: 20},
				},
				Battlefield: permanentsNamed(tc.lands...),
			})

			mustCastFromHandAndResolve(t, g)

			if got := len(g.Hand(0)); got != tc.want {
				t.Errorf("len(Hand(0)) = %d, want %d", got, tc.want)
			}
			if got, want := mustPlayer(t, g, 0).Life, 20-tc.want; got != want {
				t.Errorf("Player(0).Life = %d, want %d", got, want)
			}
		})
	}
}
