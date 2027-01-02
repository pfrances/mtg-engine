package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTimeWarpGivesItsTargetAnExtraTurnAfterThisOne checks "Target player takes an extra turn after this one": player 0, on turn 3, targets themselves or player 1,
// who takes turn 4, and the turn order then resumes with player 1.
func TestTimeWarpGivesItsTargetAnExtraTurnAfterThisOne(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		target model.PlayerID
		want   []model.PlayerID // the active players of turns 4 and 5
	}{
		{name: "its_caster", target: 0, want: []model.PlayerID{0, 1}},
		{name: "an_opponent", target: 1, want: []model.PlayerID{1, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Hand: []string{"Time Warp"}, Library: engine.NewLibrary("Island", "Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
				},
				Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
			})
			for _, island := range g.Permanents(0) {
				if err := g.TapForMana(0, island, engine.ManaChoice{}); err != nil {
					t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
				}
			}
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(tc.target)}}}); err != nil {
				t.Fatalf("CastSpell(0, Time Warp) returned unexpected error: %v", err)
			}
			passRound(t, g)

			var got []model.PlayerID
			for _, turn := range []int{4, 5} {
				for g.Turn() < turn {
					passRound(t, g)
				}
				got = append(got, g.ActivePlayer())
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("active players of turns 4 and 5 = %v, want %v", got, tc.want)
			}
		})
	}
}
