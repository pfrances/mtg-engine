package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// choosingMode chooses the mode of that index, and as [engine.DefaultChooser] does otherwise.
type choosingMode int

func (m choosingMode) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionChooseMode {
		return []int{int(m)}, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// atsushiDies has player 0 destroy Atsushi with Day of Judgment, their library ending in a Grizzly Bears under a Mountain, choosing the mode.
func atsushiDies(t *testing.T, mode int) *engine.Game {
	t.Helper()

	s := mainPhase([]string{"Day of Judgment"}, with(lands("Plains", 4), "Atsushi, the Blazing Sky", "Forest", "Forest")...)
	s.Players[0].Library = engine.NewLibrary("Island", "Island", "Island", "Grizzly Bears", "Mountain")
	s.Players[1].Library = engine.NewLibrary("Island", "Island", "Island")
	g := mustGameChoosingAt(t, choosingMode(mode), s)
	mustCastFromHandAndResolve(t, g)
	return g
}

// TestAtsushiLetsYouPlayTheTopTwoCardsUntilTheEndOfYourNextTurn checks "Exile the top two cards of your library. Until the end of your next turn, you may play
// those cards.".
func TestAtsushiLetsYouPlayTheTopTwoCardsUntilTheEndOfYourNextTurn(t *testing.T) {
	t.Parallel()

	g := atsushiDies(t, 0)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Mountain", "Grizzly Bears"}) {
		t.Fatalf("Exile() = %q, want Mountain and Grizzly Bears", got)
	}
	exiled := g.Exile()
	mustPassTo(t, g, g.Turn()+2, model.StepPrecombatMain)
	if _, err := g.PlayLand(0, exiled[0]); err != nil {
		t.Errorf("PlayLand(0, Mountain) in your next turn returned unexpected error: %v", err)
	}
	if err := g.CastSpell(0, exiled[1], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Grizzly Bears) in your next turn returned unexpected error: %v", err)
	}
}

// TestAtsushisCardsCantBePlayedAfterYourNextTurn checks "Until the end of your next turn".
func TestAtsushisCardsCantBePlayedAfterYourNextTurn(t *testing.T) {
	t.Parallel()

	g := atsushiDies(t, 0)
	bears := g.Exile()[1]

	mustPassTo(t, g, g.Turn()+4, model.StepPrecombatMain)

	if err := g.CastSpell(0, bears, engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, Grizzly Bears) two of your turns later returned no error")
	}
}

// TestAtsushiCreatesThreeTreasures checks "Create three Treasure tokens.".
func TestAtsushiCreatesThreeTreasures(t *testing.T) {
	t.Parallel()

	g := atsushiDies(t, 1)

	if got := countNamed(g, 0, "Treasure Token"); got != 3 {
		t.Errorf("Treasure tokens = %d, want 3", got)
	}
}
