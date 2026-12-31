package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUnwindingClockUntapsYourArtifactsInEachOtherPlayersUntapStep checks "Untap all artifacts you control during each other player's untap step.": not your creatures,
// nor the artifacts of a third player, whose step it isn't.
func TestUnwindingClockUntapsYourArtifactsInEachOtherPlayersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Unwinding Clock"},
			{Card: "Howling Mine", Tapped: true},
			{Card: "Grizzly Bears", Tapped: true},
			{Card: "Howling Mine", Owner: 2, EnteredUnder: 2, Tapped: true},
		},
	})

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := tappedOf(t, g, "Howling Mine"); !slices.Equal(got, []bool{false}) {
		t.Errorf("your tapped Howling Mines = %v, want none", got)
	}
	if got := tappedOf(t, g, "Grizzly Bears"); !slices.Equal(got, []bool{true}) {
		t.Errorf("tapped Grizzly Bears = %v, want still tapped", got)
	}
	theirs, ok := g.Object(g.Permanents(2)[0])
	if !ok || !theirs.Tapped {
		t.Errorf("player 2's Howling Mine = %+v, %t, want it still tapped", theirs, ok)
	}
}

func TestUnwindingClockLeavesAloneInYourUntapStepWhatDoesNotUntapThen(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Unwinding Clock"},
			{Card: "Grim Monolith", Tapped: true},
		},
	})

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := tappedOf(t, g, "Grim Monolith"); !slices.Equal(got, []bool{true}) {
		t.Errorf("tapped Grim Monolith = %v, want still tapped", got)
	}
}
