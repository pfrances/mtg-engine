package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// bottomer puts every card it scries on the bottom, and chooses as [engine.DefaultChooser] does otherwise.
type bottomer struct{}

func (bottomer) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionScry {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	chosen := make([]int, c.Most)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}

// TestScryLandEntersTappedAndScriesOne checks "This land enters tapped." and "When this land enters, scry 1." on each Temple.
func TestScryLandEntersTappedAndScriesOne(t *testing.T) {
	t.Parallel()

	for _, land := range []string{"Temple of Enlightenment", "Temple of Mystery", "Temple of Plenty", "Temple of Malice",
		"Temple of Epiphany", "Temple of Malady", "Temple of Silence", "Temple of Triumph"} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, bottomer{}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{land}, Library: engine.NewLibrary("Forest", "Island")}, {Life: 20}},
			})

			id, err := g.PlayLand(0, g.Hand(0)[0])
			if err != nil {
				t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", land, err)
			}
			mustResolveStack(t, g)

			if o, _ := g.Object(id); !o.Tapped {
				t.Errorf("%s entered untapped", land)
			}
			if got, want := names(g, g.Library(0)), []string{"Island", "Forest"}; !slices.Equal(got, want) {
				t.Errorf("Library(0) = %q, want %q: Island, its top card, on the bottom", got, want)
			}
		})
	}
}
