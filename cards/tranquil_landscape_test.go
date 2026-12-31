package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTranquilLandscapeFetchesABasicForestPlainsOrIsland checks "{T}, Sacrifice this land: Search your library for a basic Forest, Plains, or Island card, put it
// onto the battlefield tapped, then shuffle.": a basic Swamp and a nonbasic Forest aren't ones.
func TestTranquilLandscapeFetchesABasicForestPlainsOrIsland(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		top  string
		want []string
	}{{top: "Forest", want: []string{"Forest"}}, {top: "Plains", want: []string{"Plains"}}, {top: "Island", want: []string{"Island"}}, {top: "Swamp"}, {top: "Dryad Arbor"}} {
		t.Run(tc.top, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(tc.top)}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Tranquil Landscape"}},
			})

			if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, Tranquil Landscape, 1) returned unexpected error: %v", err)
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

// TestTranquilLandscapeCycles checks "Cycling {G}{W}{U}" (702.29a).
func TestTranquilLandscapeCycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Tranquil Landscape"}, Library: engine.NewLibrary("Swamp")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Plains"}, {Card: "Island"}},
	})

	if err := g.ActivateAbility(0, g.Hand(0)[0], 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Tranquil Landscape, 2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
