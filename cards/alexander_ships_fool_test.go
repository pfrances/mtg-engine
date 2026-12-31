package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestAlexanderDealsTheGreatestRevealedManaValueToARandomOpponent(t *testing.T) {
	t.Parallel()
	hit := map[model.PlayerID]bool{}
	for seed := range uint64(16) {
		g := mustAlexanderGame(t, seed)
		if err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, Alexander, 0) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		for p := range model.PlayerID(3) {
			if got := len(g.Hand(p)); got != 1 {
				t.Fatalf("seed %d: len(Hand(%d)) = %d, want 1", seed, p, got)
			}
		}
		life := lifeOfEach(g)
		switch {
		case slices.Equal(life, []int{20, 15, 20}):
			hit[1] = true
		case slices.Equal(life, []int{20, 20, 15}):
			hit[2] = true
		default:
			t.Fatalf("seed %d: life = %v, want 5 damage to one opponent", seed, life)
		}
	}
	if len(hit) != 2 {
		t.Errorf("opponents dealt damage over the seeds = %v, want both", hit)
	}
}

// mustAlexanderGame is a game of three players from the seed, in which player 0 controls Alexander, and each player's library has one card:
// theirs a Grizzly Bears, mana value 2, player 1's a Serra Angel, mana value 5, player 2's a Plains, mana value 0.
func mustAlexanderGame(t *testing.T, seed uint64) *engine.Game {
	t.Helper()

	return mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Grizzly Bears")},
			{Life: 20, Library: engine.NewLibrary("Serra Angel")},
			{Life: 20, Library: engine.NewLibrary("Plains")},
		},
		Battlefield: []engine.Permanent{{Card: "Alexander, Ship's Fool"}},
	})
}
