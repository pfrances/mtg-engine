package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPerilousAndContaminatedLandscapeFetchOnlyTheirBasicLands checks "{T}, Sacrifice this land: Search your library for a basic [one of three types] card, put it
// onto the battlefield tapped, then shuffle.": a basic land of another type and a nonbasic land of a listed one aren't ones.
func TestPerilousAndContaminatedLandscapeFetchOnlyTheirBasicLands(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		land, top string
		found     bool
	}{
		{land: "Perilous Landscape", top: "Island", found: true},
		{land: "Perilous Landscape", top: "Mountain", found: true},
		{land: "Perilous Landscape", top: "Plains", found: true},
		{land: "Perilous Landscape", top: "Swamp"},
		{land: "Perilous Landscape", top: "Irrigated Farmland"},
		{land: "Contaminated Landscape", top: "Plains", found: true},
		{land: "Contaminated Landscape", top: "Island", found: true},
		{land: "Contaminated Landscape", top: "Swamp", found: true},
		{land: "Contaminated Landscape", top: "Mountain"},
		{land: "Contaminated Landscape", top: "Irrigated Farmland"},
	} {
		t.Run(tc.land+"/"+tc.top, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(tc.top)}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: tc.land}},
			})

			if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, %s, 1) returned unexpected error: %v", tc.land, err)
			}
			mustResolveStack(t, g)

			var want []string
			if tc.found {
				want = []string{tc.top}
			}
			if got := names(g, g.Permanents(0)); !slices.Equal(got, want) {
				t.Errorf("Permanents(0) = %q, want %q", got, want)
			}
			for _, id := range g.Permanents(0) {
				if o, _ := g.Object(id); !o.Tapped {
					t.Errorf("%s entered untapped", tc.top)
				}
			}
		})
	}
}

// TestPerilousAndContaminatedLandscapeCycle checks "Cycling {U}{R}{W}" and "Cycling {W}{U}{B}" (702.29a): each of the three colors is needed.
func TestPerilousAndContaminatedLandscapeCycle(t *testing.T) {
	t.Parallel()

	for land, lands := range map[string][]string{
		"Perilous Landscape":     {"Island", "Mountain", "Plains"},
		"Contaminated Landscape": {"Plains", "Island", "Swamp"},
	} {
		for missing := -1; missing < len(lands); missing++ {
			controlled := slices.Clone(lands)
			if missing >= 0 {
				controlled[missing] = "Forest"
			}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{land}, Library: engine.NewLibrary("Forest")}, {Life: 20}},
				Battlefield: permanentsNamed(controlled...),
			})

			err := g.ActivateAbility(0, g.Hand(0)[0], 2, engine.CastChoices{})

			if activated := err == nil; activated != (missing < 0) {
				t.Errorf("ActivateAbility(0, %s, 2) with %q returned %v, want an error = %t", land, controlled, err, missing >= 0)
			}
		}
	}
}
