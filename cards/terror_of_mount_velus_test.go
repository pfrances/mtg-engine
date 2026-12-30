package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestTerrorOfMountVelusGivesItsControllersCreaturesDoubleStrikeUntilEndOfTurn checks "When this creature enters, creatures you control gain double strike until
// end of turn.": not an opponent's, and not after the turn.
func TestTerrorOfMountVelusGivesItsControllersCreaturesDoubleStrikeUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Terror of Mount Velus", "Grizzly Bears"}, with(opponents("Grizzly Bears"), append([]string{"Hill Giant"}, "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Forest", "Forest")...)...))
	doubleStrikes := func() []bool {
		var out []bool
		for _, c := range []struct {
			player model.PlayerID
			name   string
		}{{0, "Hill Giant"}, {0, "Terror of Mount Velus"}, {1, "Grizzly Bears"}} {
			out = append(out, mustPermanentNamed(t, g, c.player, c.name).Keywords.Has(model.KeywordDoubleStrike))
		}
		return out
	}

	mustCastAndResolve(t, g, "Terror of Mount Velus")
	if got, want := doubleStrikes(), []bool{true, true, false}; !slices.Equal(got, want) {
		t.Errorf("double strike of Hill Giant, the Terror and an opponent's creature = %v, want %v", got, want)
	}

	mustCastAndResolve(t, g, "Grizzly Bears")
	if mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordDoubleStrike) {
		t.Error("a creature that entered after the ability resolved has double strike (611.2c)")
	}

	mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)
	if got, want := doubleStrikes(), []bool{false, true, false}; !slices.Equal(got, want) {
		t.Errorf("next turn = %v, want %v", got, want)
	}
}
