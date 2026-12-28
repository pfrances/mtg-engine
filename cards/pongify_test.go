package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPongifyGivesTheControllerOfTheDestroyedCreatureAnApe checks "Destroy target creature. It can't be regenerated. Its controller creates a 3/3 green Ape
// creature token.": the controller of the creature gets the token, and an indestructible
// creature stays, and its controller gets the token all the same.
func TestPongifyGivesTheControllerOfTheDestroyedCreatureAnApe(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		creature  string
		destroyed bool
	}{
		{creature: "Hill Giant", destroyed: true},
		{creature: "Darksteel Myr"},
	} {
		t.Run(tc.creature, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Pongify"}}, {Life: 20}},
				Battlefield: append(permanentsNamed("Island"), engine.Permanent{Card: tc.creature, Owner: 1, EnteredUnder: 1}),
			})

			mustCast(t, g, "Pongify", model.TargetObject(g.Permanents(1)[0]))
			mustResolveStack(t, g)

			ape := mustPermanentNamed(t, g, 1, "Ape Token")
			if ape.Power != 3 || ape.Toughness != 3 || ape.Colors != model.NewColors(model.ColorGreen) || !ape.Subtypes.Has("Ape") {
				t.Errorf("Ape Token = %d/%d, colors %v, subtypes %v, want a 3/3 green Ape", ape.Power, ape.Toughness, ape.Colors, ape.Subtypes)
			}
			if got := len(g.Graveyard(1)) == 1; got != tc.destroyed {
				t.Errorf("Graveyard(1) = %q, want destroyed %t", names(g, g.Graveyard(1)), tc.destroyed)
			}
		})
	}
}
