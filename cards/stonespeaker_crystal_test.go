package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestStonespeakerCrystalExilesAnyNumberOfGraveyardsAndDraws checks "{2}, {T}, Sacrifice this artifact: Exile any number of target players' graveyards. Draw a card."
// The targeted players' graveyards are exiled, the others' left, and its own controller may be among them.
func TestStonespeakerCrystalExilesAnyNumberOfGraveyardsAndDraws(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		targets []model.Target
		want    [3]int // cards left in each graveyard; the Crystal, sacrificed as a cost, is in its controller's before the ability resolves
	}{
		{name: "none", targets: nil, want: [3]int{2, 1, 1}},
		{name: "every_player", targets: []model.Target{model.TargetPlayer(0), model.TargetPlayer(1), model.TargetPlayer(2)}, want: [3]int{0, 0, 0}},
		{name: "one_opponent", targets: []model.Target{model.TargetPlayer(2)}, want: [3]int{2, 1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary("Swamp"), Graveyard: []string{"Forest"}},
					{Life: 20, Graveyard: []string{"Island"}},
					{Life: 20, Graveyard: []string{"Plains"}},
				},
				Battlefield: []engine.Permanent{{Card: "Stonespeaker Crystal"}, {Card: "Forest"}, {Card: "Forest"}},
			})

			err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{Targets: [][]model.Target{tc.targets}})
			if err != nil {
				t.Fatalf("ActivateAbility(0, Stonespeaker Crystal, 1) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			var got [3]int
			for p := range got {
				got[p] = len(g.Graveyard(model.PlayerID(p)))
			}
			if got != tc.want {
				t.Errorf("cards in the graveyards = %v, want %v", got, tc.want)
			}
			if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
				t.Errorf("Hand(0) = %q, want %q", got, want)
			}
		})
	}
}
