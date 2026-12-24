package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSeaOfCloudsEntersUntappedWithTwoOrMoreOpponents checks "This land enters tapped unless you have two or more opponents.": a player who has lost is no longer one (800.4a).
func TestSeaOfCloudsEntersUntappedWithTwoOrMoreOpponents(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		players []engine.PlayerStart // those beside player 0
		tapped  bool
	}{
		{name: "one_opponent", players: []engine.PlayerStart{{Life: 20}}, tapped: true},
		{name: "two_opponents", players: []engine.PlayerStart{{Life: 20}, {Life: 20}}},
		{name: "three_opponents", players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}}},
		{name: "one_of_two_opponents_has_lost", players: []engine.PlayerStart{{Life: 20}, {Life: 0}}, tapped: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: append([]engine.PlayerStart{{Life: 20, Hand: []string{"Sea of Clouds"}}}, tc.players...),
			})

			id, err := g.PlayLand(0, g.Hand(0)[0])
			if err != nil {
				t.Fatalf("PlayLand(0, Sea of Clouds) returned unexpected error: %v", err)
			}

			if o, _ := g.Object(id); o.Tapped != tc.tapped {
				t.Errorf("Sea of Clouds entered tapped = %t, want %t", o.Tapped, tc.tapped)
			}
		})
	}
}
