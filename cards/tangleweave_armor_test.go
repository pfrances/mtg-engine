package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTangleweaveArmorGivesTheGreatestManaValueAmongYourCommanders checks living weapon (702.92a) and "Equipped creature gets +X/+X, where X is the greatest
// mana value among your commanders": player 1's Ghalta counts for nothing.
func TestTangleweaveArmorGivesTheGreatestManaValueAmongYourCommanders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []engine.Commander
		want       int
	}{
		{name: "one", commanders: []engine.Commander{{Card: "Arasta of the Endless Web"}}, want: 4},
		{name: "the_greatest_of_two", commanders: []engine.Commander{{Card: "Rograkh, Son of Rohgahh"}, {Card: "Ishai, Ojutai Dragonspeaker"}}, want: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Tangleweave Armor"}, forests(4)...)
			s.Players[0].Commanders = tc.commanders
			s.Players[1].Commanders = []engine.Commander{{Card: "Ghalta, Primal Hunger"}}
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

			mustCastFromHandAndResolve(t, g)
			mustResolveStack(t, g)

			germ := mustPermanentNamed(t, g, 0, "Phyrexian Germ Token")
			if germ.Power != tc.want || germ.Toughness != tc.want {
				t.Errorf("the Germ is %d/%d, want %d/%d", germ.Power, germ.Toughness, tc.want, tc.want)
			}
		})
	}
}
