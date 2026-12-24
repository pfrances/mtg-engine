package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestQueensDiamondsManaCastsOnlyYourCommander checks "Choose a color. Add one mana of that color for each charge counter on Queen's Diamond. Spend this mana only to cast your commander.":
// with four charge counters and a Plains, Tobias Andrion is cast from the command zone, and Grizzly Bears, which the green mana would pay, isn't (106.6).
func TestQueensDiamondsManaCastsOnlyYourCommander(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		color model.Color
		zone  func(g *engine.Game) model.ObjectID
		want  bool
	}{
		{name: "your commander", color: model.ColorBlue, zone: func(g *engine.Game) model.ObjectID { return g.CommandZone(0)[0] }, want: true},
		{name: "another creature spell", color: model.ColorGreen, zone: func(g *engine.Game) model.ObjectID { return g.Hand(0)[0] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameOfFormatAt(t, model.FormatCommander, nil, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 40, Hand: []string{"Grizzly Bears"}, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
					{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
				},
				Battlefield: []engine.Permanent{{Card: "Queen's Diamond", Counters: model.CountersOf(model.CounterKindCharge, 4)}, {Card: "Plains"}},
			})
			diamond := g.Permanents(0)[0]
			if err := g.TapForMana(0, diamond, engine.ManaChoice{Color: tc.color}); err != nil {
				t.Fatalf("TapForMana(0, Queen's Diamond) returned unexpected error: %v", err)
			}

			err := g.CastSpell(0, tc.zone(g), engine.CastChoices{})
			if (err == nil) != tc.want {
				t.Errorf("CastSpell(0, %s) returned error %v, want cast %t", tc.name, err, tc.want)
			}
		})
	}
}
