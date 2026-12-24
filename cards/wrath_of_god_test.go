package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWrathOfGodDestroysAllCreatures checks "Destroy all creatures. They can't be regenerated.", its caster's creature among them.
func TestWrathOfGodDestroysAllCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Wrath of God"}}, {Life: 20}},
		Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Plains"}}, 4),
			engine.Permanent{Card: "Grizzly Bears"},
			engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1},
		),
	})

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"Plains", "Plains", "Plains", "Plains"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Permanents(1)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
}
