package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestCampusScriesOne checks "{4}, {T}: Scry 1." on each Campus.
func TestCampusScriesOne(t *testing.T) {
	t.Parallel()

	for _, land := range []string{"Lorehold Campus", "Prismari Campus", "Quandrix Campus", "Silverquill Campus", "Witherbloom Campus"} {
		t.Run(land, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, bottomer{}, mainPhase(nil, permanentsNamed(land, "Island", "Island", "Island", "Island")...))

			mustActivate(t, g, land, 3, engine.CastChoices{})
			mustResolveStack(t, g)

			if got, want := names(g, g.Library(0)), []string{"Island", "Forest", "Island", "Forest", "Island", "Forest"}; !slices.Equal(got, want) {
				t.Errorf("Library(0) = %q, want %q: Island, its top card, on the bottom", got, want)
			}
		})
	}
}
