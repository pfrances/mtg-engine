package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShatterskullSmashingDividesTwiceXFromXOfSix checks "If X is 6 or more, Shatterskull Smashing deals twice X damage divided as you choose among them instead.".
func TestShatterskullSmashingDividesTwiceXFromXOfSix(t *testing.T) {
	t.Parallel()

	mountain := engine.Permanent{Card: "Mountain"}
	for x, divided := range map[int]int{5: 5, 6: 12} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Shatterskull Smashing"}}, {Life: 20}},
			Battlefield: []engine.Permanent{mountain, mountain, mountain, mountain, mountain, mountain, mountain, mountain,
				{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}},
		})

		got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{X: x}).Modes[0].Targets[0].Divide

		if got != divided {
			t.Errorf("X of %d: the damage divided = %d, want %d", x, got, divided)
		}
	}
}
