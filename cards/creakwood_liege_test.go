package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCreakwoodLiegeBoostsOtherBlackAndGreenCreatures checks "Other black creatures you control get +1/+1.", "Other green creatures you control get +1/+1.".
// and "At the beginning of your upkeep, you may create a 1/1 black and green Worm creature token.": the Worm, both colors, gets both.
func TestCreakwoodLiegeBoostsOtherBlackAndGreenCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 2, Active: 1, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: with(opponents("Grizzly Bears"), "Creakwood Liege", "Grizzly Bears", "Typhoid Rats", "Hill Giant"),
	})
	mustPassTo(t, g, 3, model.StepDraw)

	for name, want := range map[string]int{"Creakwood Liege": 2, "Grizzly Bears": 3, "Typhoid Rats": 2, "Hill Giant": 3, "Worm Token": 3} {
		if got := mustPermanentNamed(t, g, 0, name).Power; got != want {
			t.Errorf("%s has power %d, want %d", name, got, want)
		}
	}
	if got := mustPermanentNamed(t, g, 1, "Grizzly Bears").Power; got != 2 {
		t.Errorf("the opponent's Grizzly Bears has power %d, want 2", got)
	}
}
