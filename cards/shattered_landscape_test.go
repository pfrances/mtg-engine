package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestShatteredLandscapeFetchesABasicMountainPlainsOrSwamp checks "{T}, Sacrifice this land: Search your library for a basic Mountain, Plains, or Swamp card, put it
// onto the battlefield tapped, then shuffle.": a basic Forest and a nonbasic Swamp aren't ones.
func TestShatteredLandscapeFetchesABasicMountainPlainsOrSwamp(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		top  string
		want []string
	}{{top: "Mountain", want: []string{"Mountain"}}, {top: "Plains", want: []string{"Plains"}}, {top: "Swamp", want: []string{"Swamp"}}, {top: "Forest"}, {top: "Canyon Slough"}} {
		t.Run(tc.top, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(tc.top)}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Shattered Landscape"}},
			})

			if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, Shattered Landscape, 1) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Permanents(0)); !slices.Equal(got, tc.want) {
				t.Errorf("Permanents(0) = %q, want %q", got, tc.want)
			}
			for _, id := range g.Permanents(0) {
				if o, _ := g.Object(id); !o.Tapped {
					t.Errorf("%s entered untapped", tc.top)
				}
			}
		})
	}
}

// TestShatteredLandscapeCycles checks "Cycling {R}{W}{B}" (702.29a).
func TestShatteredLandscapeCycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Shattered Landscape"}, Library: engine.NewLibrary("Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Plains"}, {Card: "Swamp"}},
	})

	if err := g.ActivateAbility(0, g.Hand(0)[0], 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Shattered Landscape, 2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestShatteredLandscapeFindingNothingStillShuffles checks "then shuffle" (701.24a) with no card to find.
func TestShatteredLandscapeFindingNothingStillShuffles(t *testing.T) {
	t.Parallel()

	library := []string{"Sol Ring", "Grizzly Bears", "Counterspell", "Dismember", "Farseek", "Rout", "Silence", "Berserk"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Shattered Landscape"}},
	})

	if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Shattered Landscape, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Library(0)); slices.Equal(got, library) || len(got) != len(library) {
		t.Errorf("Library(0) = %q, want the %d cards shuffled", got, len(library))
	}
}
