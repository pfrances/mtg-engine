package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCommandChairAddsManaOfOneColor checks "{T}: Add three mana of any one color." and "{T}: Add X mana of any one color, where X is the greatest mana value among commanders
// you control.": with Tobias Andrion, mana value 5, under your control, under an opponent's, or in your command zone.
func TestCommandChairAddsManaOfOneColor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		ability   int
		commander []engine.Permanent
		want      int
	}{
		{name: "three", ability: 1, want: 3},
		{name: "your commander", ability: 2, commander: []engine.Permanent{{Card: "Tobias Andrion"}}, want: 5},
		{name: "your commander another player controls", ability: 2, commander: []engine.Permanent{{Card: "Tobias Andrion", EnteredUnder: 1}}},
		{name: "your commander in the command zone", ability: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
				},
				Battlefield: append([]engine.Permanent{{Card: "Command Chair"}}, tc.commander...),
			})

			err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: tc.ability, Color: model.ColorBlack})
			if err != nil {
				t.Fatalf("TapForMana(0, Command Chair, {Ability: %d}) returned unexpected error: %v", tc.ability, err)
			}
			if got := g.ManaInPool(0, model.ColorBlack); got != tc.want {
				t.Errorf("ManaInPool(0, Black) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestCommandChairEntersTapped checks "This artifact enters tapped.".
func TestCommandChairEntersTapped(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Command Chair"}}, {Life: 20}},
	}
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)

	chair := g.Permanents(0)[len(g.Permanents(0))-1]
	if tapped, ok := g.IsTapped(chair); !ok || !tapped {
		t.Errorf("IsTapped(Command Chair) = %t, %t, want true", tapped, ok)
	}
}
