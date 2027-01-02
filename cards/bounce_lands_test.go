package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// returningToHand returns the object of its name if it is offered, the first one offered otherwise, and chooses as [engine.DefaultChooser] does for the rest.
type returningToHand string

func (name returningToHand) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionReturnToHand {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{max(0, slices.IndexFunc(c.Options, func(o choices.Option) bool { return nameOf(v, o.Object) == string(name) }))}, true
}

// TestBounceLandReturnsALandYouControl checks "When this land enters, return a land you control to its owner's hand." on each land that says it:
// one of its controller's, the land itself when they have no other.
func TestBounceLandReturnsALandYouControl(t *testing.T) {
	t.Parallel()

	for _, land := range []string{"Golgari Rot Farm", "Gruul Turf", "Rakdos Carnarium"} {
		for _, tc := range []struct {
			name        string
			battlefield []engine.Permanent
			returned    string
		}{
			{name: "another_land", battlefield: permanentsNamed("Swamp", "Forest"), returned: "Forest"},
			{name: "only_an_opponents", battlefield: opponents("Forest"), returned: land},
		} {
			t.Run(land+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				g := mustGameChoosingAt(t, returningToHand("Forest"), mainPhase([]string{land}, tc.battlefield...))

				if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
					t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", land, err)
				}
				mustResolveStack(t, g)

				if got, want := names(g, g.Hand(0)), []string{tc.returned}; !slices.Equal(got, want) {
					t.Errorf("Hand(0) = %q, want %q", got, want)
				}
			})
		}
	}
}

// TestBounceLandAddsBothColorsAtOnce checks "{T}: Add {X}{Y}." on each land that says it of its two colors.
func TestBounceLandAddsBothColorsAtOnce(t *testing.T) {
	t.Parallel()

	for land, want := range map[string][2]model.Color{
		"Golgari Rot Farm": {model.ColorBlack, model.ColorGreen},
		"Gruul Turf":       {model.ColorRed, model.ColorGreen},
		"Rakdos Carnarium": {model.ColorBlack, model.ColorRed},
	} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, permanentsNamed(land)...))

			mustTapAbility(t, g, g.Permanents(0)[0], 2)

			if pool := mustPlayer(t, g, 0).ManaPool; pool[want[0]] != 1 || pool[want[1]] != 1 {
				t.Errorf("Player(0).ManaPool = %v, want one %v and one %v", pool, want[0], want[1])
			}
		})
	}
}
