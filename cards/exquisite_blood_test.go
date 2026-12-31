package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestExquisiteBloodGainsTheLifeItsOpponentsLoseAndNotItsControllers checks "Whenever an opponent loses life, you gain that much life.": Night's Whisper's
// 2 life lost by its controller's opponent is gained, and that lost by its controller is not.
func TestExquisiteBloodGainsTheLifeItsOpponentsLoseAndNotItsControllers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caster model.PlayerID
		life   []int
	}{
		{name: "its_controllers_opponent", caster: 1, life: []int{22, 18}},
		{name: "its_controller", caster: 0, life: []int{18, 20}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			swamp := engine.Permanent{Card: "Swamp", Owner: tc.caster, EnteredUnder: tc.caster}
			player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Forest")}
			players := []engine.PlayerStart{player, player}
			players[tc.caster].Hand = []string{"Night's Whisper"}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Active: tc.caster, Step: model.StepPrecombatMain,
				Players:     players,
				Battlefield: []engine.Permanent{{Card: "Exquisite Blood"}, swamp, swamp},
			})
			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, Night's Whisper) returned unexpected error: %v", tc.caster, err)
			}
			mustResolveStack(t, g)

			if got := lifeOfEach(g); !slices.Equal(got, tc.life) {
				t.Errorf("Night's Whisper cast by player %d: life totals = %v, want %v", tc.caster, got, tc.life)
			}
		})
	}
}
