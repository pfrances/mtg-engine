package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTamiyosLogbookCostsOneLessForEachOtherArtifact checks "This ability costs {1} less to activate for each other artifact you control." (602.2b, 601.2f): it is of generic mana alone (118.7a),
// so {U} is left, and it is counted against what other effects add before the cost is floored.
func TestTamiyosLogbookCostsOneLessForEachOtherArtifact(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		others []engine.Permanent
		want   int // the generic mana left
	}{
		{name: "itself alone", want: 5},
		{name: "two others", others: plates(2), want: 3},
		{name: "another Logbook", others: permanentsNamed("Tamiyo's Logbook"), want: 4},
		{name: "a creature", others: permanentsNamed("Grizzly Bears"), want: 5},
		{name: "an opponent's artifact", others: opponents("Darksteel Plate"), want: 5},
		{name: "six others", others: plates(6), want: 0},
		{name: "six others and a cost of {2} more", others: append(plates(6), permanentsNamed("Suppression Field")...), want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for _, islands := range []int{tc.want, tc.want + 1} {
				g := mustGameAt(t, mainPhase(nil, slices.Concat(permanentsNamed("Tamiyo's Logbook"), lands("Island", islands), tc.others)...))
				logbook := mustPermanentNamed(t, g, 0, "Tamiyo's Logbook").ID
				enough := islands > tc.want

				got := mustListedActivation(t, g, logbook)

				if want := (model.ManaCost{Generic: tc.want, Symbols: model.Mana{model.ColorBlue: 1}}); got.Cost.Mana != want || got.Payable != enough {
					t.Errorf("with %d Islands, Actions(0) lists the ability at %+v, payable %t; want %+v, payable %t", islands, got.Cost.Mana, got.Payable, want, enough)
				}
				if err := g.ActivateAbility(0, logbook, 0, engine.CastChoices{}); (err == nil) != enough {
					t.Errorf("with %d Islands, ActivateAbility(0, Tamiyo's Logbook) error = %v, want it activated = %t", islands, err, enough)
				}
				mustResolveStack(t, g)
				if got := handSize(g) == 1; got != enough {
					t.Errorf("with %d Islands, a card drawn = %t, want %t", islands, got, enough)
				}
			}
		})
	}
}
