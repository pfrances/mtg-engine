package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGenerousGiftDestroysAnyPermanentAndItsControllerGetsAnElephant checks "Destroy target permanent. Its controller creates a 3/3 green Elephant creature token.".
func TestGenerousGiftDestroysAnyPermanentAndItsControllerGetsAnElephant(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Generous Gift"}, append(lands("Plains", 3), opponents("Island")...)...))

	mustCast(t, g, "Generous Gift", model.TargetObject(mustPermanentNamed(t, g, 1, "Island").ID))
	mustResolveStack(t, g)

	token := mustPermanentNamed(t, g, 1, "Elephant Token")
	if token.Power != 3 || token.Toughness != 3 || token.Colors != model.NewColors(model.ColorGreen) || countNamed(g, 1, "Island") != 0 {
		t.Errorf("the token is %d/%d of colors %v beside %d Islands, want a 3/3 green one and none", token.Power, token.Toughness, token.Colors, countNamed(g, 1, "Island"))
	}
}
