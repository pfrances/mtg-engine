package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestReflectingPoolAddsATypeOfManaALandYouControlCouldProduce checks "{T}: Add one mana of any type that a land you control could produce.".
func TestReflectingPoolAddsATypeOfManaALandYouControlCouldProduce(t *testing.T) {
	t.Parallel()

	pool := engine.Permanent{Card: "Reflecting Pool"}
	tests := []struct {
		name        string
		battlefield []engine.Permanent // besides player 0's Reflecting Pool
		color       model.Color
		adds        int // mana of the color added
		want        error
	}{
		{name: "a color", battlefield: []engine.Permanent{{Card: "Forest"}}, color: model.ColorGreen, adds: 1},
		{name: "colorless, a type", battlefield: []engine.Permanent{{Card: "Reliquary Tower"}}, color: model.ColorColorless, adds: 1},
		{name: "through your Exotic Orchard", battlefield: []engine.Permanent{{Card: "Exotic Orchard"}, {Card: "Island", Owner: 1, EnteredUnder: 1}}, color: model.ColorBlue, adds: 1},
		{name: "not colorless through your Exotic Orchard, which adds colors", battlefield: []engine.Permanent{{Card: "Exotic Orchard"}, {Card: "Reliquary Tower", Owner: 1, EnteredUnder: 1}}, color: model.ColorColorless},
		{name: "not colorless through their Reflecting Pool, which your Exotic Orchard looks at", battlefield: []engine.Permanent{{Card: "Exotic Orchard"}, {Card: "Reflecting Pool", Owner: 1, EnteredUnder: 1}, {Card: "Reliquary Tower", Owner: 1, EnteredUnder: 1}}, color: model.ColorColorless},
		{name: "an opponent's land", battlefield: []engine.Permanent{{Card: "Forest", Owner: 1, EnteredUnder: 1}}, color: model.ColorGreen},
		{name: "a type none produces", battlefield: []engine.Permanent{{Card: "Forest"}}, color: model.ColorColorless, want: engine.ErrColorCantBeAdded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, append([]engine.Permanent{pool}, tc.battlefield...)...))

			err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Reflecting Pool").ID, engine.ManaChoice{Color: tc.color})

			if !errors.Is(err, tc.want) {
				t.Fatalf("TapForMana(0, Reflecting Pool, {Color: %v}) = %v, want %v", tc.color, err, tc.want)
			}
			if got := mustPlayer(t, g, 0).ManaPool[tc.color]; got != tc.adds {
				t.Errorf("Player(0).ManaPool[%v] = %d, want %d", tc.color, got, tc.adds)
			}
		})
	}
}

// TestReflectingPoolAddsNoManaWhenNoLandCouldProduceAny checks "any type that a land you control could produce" among lands that only look at lands (106.7):
// two Reflecting Pools add nothing, and an opponent's Reflecting Pool gives Exotic Orchard only what their own lands could produce.
func TestReflectingPoolAddsNoManaWhenNoLandCouldProduceAny(t *testing.T) {
	t.Parallel()

	for _, other := range []engine.Permanent{{Card: "Reflecting Pool"}, {Card: "Reflecting Pool", Owner: 1, EnteredUnder: 1}} {
		g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Reflecting Pool"}, other))

		if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Color: model.ColorGreen}); err != nil {
			t.Fatalf("TapForMana(0, Reflecting Pool, {Color: G}) beside %v returned unexpected error: %v", other, err)
		}

		if got := mustPlayer(t, g, 0).ManaPool[model.ColorGreen]; got != 0 {
			t.Errorf("Player(0).ManaPool(G) beside %v = %d, want 0", other, got)
		}
	}
}
