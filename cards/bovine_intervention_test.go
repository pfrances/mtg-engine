package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestBovineInterventionDestroysAnArtifactOrCreatureForAnOx checks "Destroy target artifact or creature. Its controller creates a 2/2 white Ox creature token.".
func TestBovineInterventionDestroysAnArtifactOrCreatureForAnOx(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Bovine Intervention"}, append(lands("Plains", 2), opponents("Sol Ring", "Hill Giant", "Propaganda", "Island")...)...))

	got := targetNames(g, g.Hand(0)[0])
	slices.Sort(got)
	if want := []string{"Hill Giant", "Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Bovine Intervention can target %q, want %q", got, want)
	}

	mustCast(t, g, "Bovine Intervention", model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID))
	mustResolveStack(t, g)

	token := mustPermanentNamed(t, g, 1, "Ox Token")
	if token.Power != 2 || token.Toughness != 2 || token.Colors != model.NewColors(model.ColorWhite) {
		t.Errorf("the token is %d/%d of colors %v, want a 2/2 white one", token.Power, token.Toughness, token.Colors)
	}
}
