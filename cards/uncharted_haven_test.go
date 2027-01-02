package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUnchartedHavenAddsTheColorChosenWhichExoticOrchardCanAddToo checks "This land enters tapped. As it enters, choose a color." and "{T}: Add one mana of the chosen color.":
// the opponent's Exotic Orchard can add the color chosen and no other, as it is what the Haven could produce (106.7, 607.2d).
func TestUnchartedHavenAddsTheColorChosenWhichExoticOrchardCanAddToo(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		color model.Color
		want  int
	}{{color: model.ColorBlue, want: 1}, {color: model.ColorGreen}} {
		t.Run(tc.color.String(), func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, paintingWith(model.ColorBlue), engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Uncharted Haven"}}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Exotic Orchard", Owner: 1, EnteredUnder: 1}},
			})
			if _, err := g.PlayLand(0, mustInHand(t, g, "Uncharted Haven")); err != nil {
				t.Fatalf("PlayLand(0, Uncharted Haven) returned unexpected error: %v", err)
			}
			if o, _ := g.Object(mustPermanentNamed(t, g, 0, "Uncharted Haven").ID); !o.Tapped {
				t.Error("Uncharted Haven Tapped = false, want true")
			}
			mustPass(t, g, 0)

			err := g.TapForMana(1, mustPermanentNamed(t, g, 1, "Exotic Orchard").ID, engine.ManaChoice{Color: tc.color})
			if (err == nil) != (tc.want == 1) {
				t.Errorf("TapForMana(1, Exotic Orchard, {Color: %v}) error = %v, want an error: %t", tc.color, err, tc.want == 0)
			}
			if got := mustPlayer(t, g, 1).ManaPool[tc.color]; got != tc.want {
				t.Errorf("Player(1).ManaPool[%v] = %d, want %d", tc.color, got, tc.want)
			}
		})
	}
}
