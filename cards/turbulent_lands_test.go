package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTurbulentLandEntersTappedUnlessYourOpponentsControlEightOrMoreLands checks "This land enters tapped unless your opponents control eight or more lands.",
// all opponents counted together, and the two basic land types of each, so the mana of each (305.6).
func TestTurbulentLandEntersTappedUnlessYourOpponentsControlEightOrMoreLands(t *testing.T) {
	t.Parallel()

	forestsOf := func(p model.PlayerID, n int) []engine.Permanent {
		return slices.Repeat([]engine.Permanent{{Card: "Forest", Owner: p, EnteredUnder: p}}, n)
	}
	cases := []struct {
		name        string
		battlefield []engine.Permanent
		tapped      bool
	}{
		{name: "no_land", tapped: true},
		{name: "seven_of_one_opponent", battlefield: forestsOf(1, 7), tapped: true},
		{name: "eight_of_one_opponent", battlefield: forestsOf(1, 8)},
		{name: "four_of_each_of_two_opponents", battlefield: append(forestsOf(1, 4), forestsOf(2, 4)...)},
		{name: "eight_of_your_own", battlefield: forestsOf(0, 8), tapped: true},
		{name: "seven_of_an_opponent_and_one_of_your_own", battlefield: append(forestsOf(1, 7), forestsOf(0, 1)...), tapped: true},
		{name: "seven_lands_and_an_artifact_of_an_opponent", battlefield: append(forestsOf(1, 7), opponents("Sol Ring")...), tapped: true},
	}
	for _, land := range []struct {
		name          string
		first, second model.Color
	}{
		{name: "Turbulent Crater", first: model.ColorBlack, second: model.ColorRed},
		{name: "Turbulent Shore", first: model.ColorWhite, second: model.ColorBlue},
		{name: "Turbulent Wetlands", first: model.ColorBlue, second: model.ColorBlack},
		{name: "Turbulent Fen", first: model.ColorBlack, second: model.ColorGreen},
		{name: "Turbulent Moor", first: model.ColorWhite, second: model.ColorBlack},
		{name: "Turbulent Springs", first: model.ColorBlue, second: model.ColorRed},
		{name: "Turbulent Steppe", first: model.ColorRed, second: model.ColorWhite},
		{name: "Turbulent Wilderness", first: model.ColorGreen, second: model.ColorBlue},
	} {
		for _, tc := range cases {
			t.Run(land.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				g := mustGameAt(t, engine.Start{
					Turn: 3, Step: model.StepPrecombatMain,
					Players:     []engine.PlayerStart{{Life: 20, Hand: []string{land.name}}, {Life: 20}, {Life: 20}},
					Battlefield: tc.battlefield,
				})

				id, err := g.PlayLand(0, g.Hand(0)[0])
				if err != nil {
					t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", land.name, err)
				}

				if got := mustObject(t, g, id).Tapped; got != tc.tapped {
					t.Errorf("%s entered tapped = %t, want %t", land.name, got, tc.tapped)
				}
			})
		}

		t.Run(land.name+"/mana", func(t *testing.T) {
			t.Parallel()

			for ability, color := range []model.Color{land.first, land.second} {
				g := mustGameAt(t, mainPhase(nil, permanentsNamed(land.name)...))

				if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: ability}); err != nil {
					t.Fatalf("TapForMana(0, %s, %d) returned unexpected error: %v", land.name, ability, err)
				}

				if got := mustPlayer(t, g, 0).ManaPool[color]; got != 1 {
					t.Errorf("after ability %d, Player(0).ManaPool[%v] = %d, want 1", ability, color, got)
				}
			}
		})
	}
}
