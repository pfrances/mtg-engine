package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestIlysianCaryatidAddsTwoManaWhileYouControlACreatureWithPower4OrGreater checks "If you control a creature with power 4 or greater, add two mana of any one color instead.":
// an opponent's creature doesn't count.
func TestIlysianCaryatidAddsTwoManaWhileYouControlACreatureWithPower4OrGreater(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		other engine.Permanent
		want  int
	}{
		"yours":         {engine.Permanent{Card: "Colossal Dreadmaw"}, 2},
		"an opponent's": {engine.Permanent{Card: "Colossal Dreadmaw", Owner: 1, EnteredUnder: 1}, 1},
		"too small":     {engine.Permanent{Card: "Grizzly Bears"}, 1},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: "Ilysian Caryatid"}, c.other},
		})

		mustTapForColor(t, g, mustPermanentNamed(t, g, 0, "Ilysian Caryatid").ID, 0, model.ColorRed)

		if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != c.want {
			t.Errorf("%s: red mana in player 0's pool = %d, want %d", name, got, c.want)
		}
	}
}
