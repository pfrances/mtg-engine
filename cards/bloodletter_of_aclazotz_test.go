package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBloodletterOfAclazotzDoublesOnlyWhatItsOpponentsLoseDuringItsControllersTurn checks "If an opponent would lose life during your turn, they lose twice
// that much life instead.": player 0 controls it, and the 2 life of Sign in Blood is doubled for player 1 on player 0's turn alone.
func TestBloodletterOfAclazotzDoublesOnlyWhatItsOpponentsLoseDuringItsControllersTurn(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name           string
		caster, target model.PlayerID // the caster's turn
		life           []int
	}{
		{name: "an_opponent_during_its_controllers_turn", caster: 0, target: 1, life: []int{20, 16}},
		{name: "its_controller", caster: 0, target: 0, life: []int{18, 20}},
		{name: "an_opponent_during_their_turn", caster: 1, target: 1, life: []int{20, 18}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			swamp := engine.Permanent{Card: "Swamp", Owner: tc.caster, EnteredUnder: tc.caster}
			player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")}
			players := []engine.PlayerStart{player, player}
			players[tc.caster].Hand = []string{"Sign in Blood"}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Active: tc.caster, Step: model.StepPrecombatMain,
				Players:     players,
				Battlefield: []engine.Permanent{{Card: "Bloodletter of Aclazotz"}, swamp, swamp},
			})
			targets := engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(tc.target)}}}
			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], targets); err != nil {
				t.Fatalf("CastSpell(%d, Sign in Blood) returned unexpected error: %v", tc.caster, err)
			}
			mustResolveStack(t, g)

			if got := lifeOfEach(g); !slices.Equal(got, tc.life) {
				t.Errorf("life totals = %v, want %v", got, tc.life)
			}
		})
	}
}
