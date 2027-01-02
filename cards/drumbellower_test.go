package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDrumbellowerUntapsYourCreaturesInEachOtherPlayersUntapStep checks "Untap all creatures you control during each other player's untap step.": not your lands.
func TestDrumbellowerUntapsYourCreaturesInEachOtherPlayersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Drumbellower"},
			{Card: "Grizzly Bears", Tapped: true},
			{Card: "Forest", Tapped: true},
		},
	})

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := tappedOf(t, g, "Grizzly Bears"); !slices.Equal(got, []bool{false}) {
		t.Errorf("your tapped Grizzly Bears = %v, want untapped", got)
	}
	if got := tappedOf(t, g, "Forest"); !slices.Equal(got, []bool{true}) {
		t.Errorf("your tapped Forest = %v, want still tapped", got)
	}
}

func TestDrumbellowerLeavesAnOpponentsCreatureTappedInAThirdPlayersUntapStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 2, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Drumbellower"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Tapped: true}},
	})

	mustPassTo(t, g, 3, model.StepUpkeep)

	if !mustPermanentNamed(t, g, 1, "Grizzly Bears").Tapped {
		t.Errorf("the opponent's tapped Grizzly Bears untapped")
	}
}
