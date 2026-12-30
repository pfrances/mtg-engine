package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestStrokeOfMidnightDestroysANonlandPermanentAndItsControllerGetsAHuman checks "Destroy target nonland permanent. Its controller creates a 1/1 white Human creature token.":
// even if it isn't destroyed.
func TestStrokeOfMidnightDestroysANonlandPermanentAndItsControllerGetsAHuman(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, target string
		theirs       []string
	}{
		{name: "a_creature", target: "Hill Giant", theirs: []string{"Darksteel Citadel", "Darksteel Myr", "Human Token"}},
		{name: "an_indestructible_one", target: "Darksteel Myr", theirs: []string{"Darksteel Citadel", "Darksteel Myr", "Hill Giant", "Human Token"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := append(lands("Plains", 3), opponents("Hill Giant", "Darksteel Myr", "Darksteel Citadel")...)
			g := mustGameAt(t, mainPhase([]string{"Stroke of Midnight"}, battlefield...))

			mustCast(t, g, "Stroke of Midnight", model.TargetObject(mustPermanentNamed(t, g, 1, tc.target).ID))
			mustResolveStack(t, g)

			theirs := names(g, g.Permanents(1))
			slices.Sort(theirs)
			if !slices.Equal(theirs, tc.theirs) {
				t.Errorf("player 1 controls %q, want %q", theirs, tc.theirs)
			}
			token := mustPermanentNamed(t, g, 1, "Human Token")
			if token.Power != 1 || token.Toughness != 1 || token.Colors != model.NewColors(model.ColorWhite) {
				t.Errorf("the token is %d/%d of colors %v, want a 1/1 white one", token.Power, token.Toughness, token.Colors)
			}
		})
	}
}

// TestStrokeOfMidnightTargetsNoLand checks "nonland".
func TestStrokeOfMidnightTargetsNoLand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Stroke of Midnight"}, permanentsNamed("Plains", "Plains", "Plains", "Grizzly Bears")...))

	if got := targetNames(g, g.Hand(0)[0]); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Stroke of Midnight can target %q, want Grizzly Bears alone", got)
	}
}
