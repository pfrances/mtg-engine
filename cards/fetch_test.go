package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFetchLandIsSacrificedForABasicLand checks "Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.",
// and Fabled Passage's "Then if you control four or more lands, untap that land.".
func TestFetchLandIsSacrificedForABasicLand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		land   string
		others int // other lands its controller has
		tapped bool
	}{
		{name: "passage_with_three_lands", land: "Fabled Passage", others: 2, tapped: true},
		{name: "passage_with_four_lands", land: "Fabled Passage", others: 3},
		{name: "expanse_untaps_nothing", land: "Terramorphic Expanse", others: 4, tapped: true},
		{name: "cityscape", land: "Vibrant Cityscape", others: 4, tapped: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := []engine.Permanent{{Card: tc.land}}
			for range tc.others {
				battlefield = append(battlefield, engine.Permanent{Card: "Island"})
			}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Opt")}, {Life: 20}},
				Battlefield: battlefield,
			})

			if err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(0, %s, 0) returned unexpected error: %v", tc.land, err)
			}
			mustResolveStack(t, g)

			permanents := g.Permanents(0)
			forest := permanents[len(permanents)-1]
			if got := mustObject(t, g, forest).Name; got != "Forest" {
				t.Fatalf("the last permanent is %s, want Forest", got)
			}
			if o, _ := g.Object(forest); o.Tapped != tc.tapped {
				t.Errorf("Forest is tapped = %t, want %t", o.Tapped, tc.tapped)
			}
			if got := len(g.Graveyard(0)); got != 1 {
				t.Errorf("len(Graveyard(0)) = %d, want 1, %s sacrificed", got, tc.land)
			}
		})
	}
}
