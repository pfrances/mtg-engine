package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// staffStart is a start of player 0's main phase with Proteus Staff, the Islands to activate it and a Grizzly Bears that player 1 owns, under the control of the player.
func staffStart(controller model.PlayerID, step model.Step, libraries ...[]string) engine.Start {
	return engine.Start{
		Turn: 3, Step: step,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(libraries[0]...)}, {Life: 20, Library: engine.NewLibrary(libraries[1]...)}},
		Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Island"}}, 3),
			engine.Permanent{Card: "Proteus Staff"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: controller}),
	}
}

// activateStaff has player 0 activate Proteus Staff targeting the Grizzly Bears of the player.
func activateStaff(t *testing.T, g *engine.Game, controller model.PlayerID) error {
	t.Helper()

	staff := mustPermanentNamed(t, g, 0, "Proteus Staff").ID
	bears := mustPermanentNamed(t, g, controller, "Grizzly Bears").ID
	return g.ActivateAbility(0, staff, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}})
}

func TestProteusStaffHasTheControllerPutTheNextCreatureCardOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, staffStart(1, model.StepPrecombatMain, []string{"Hill Giant"}, []string{"Swamp", "Serra Angel", "Forest", "Plains"}))

	if err := activateStaff(t, g, 1); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Serra Angel"}) {
		t.Errorf("Permanents(1) = %v, want Serra Angel", got)
	}
	if got := names(g, g.Library(1)); len(got) != 4 || got[3] != "Swamp" || !slices.Contains(got[:3], "Grizzly Bears") {
		t.Errorf("Library(1) = %v, want Swamp on top of the cards put on the bottom", got)
	}
}

// TestProteusStaffHasTheControllerRevealTheirLibraryNotTheOwners has player 0 take control of the creature: it goes to its owner's library, and player 0 reveals theirs.
func TestProteusStaffHasTheControllerRevealTheirLibraryNotTheOwners(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, staffStart(0, model.StepPrecombatMain, []string{"Hill Giant"}, []string{"Serra Angel"}))

	if err := activateStaff(t, g, 0); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Hill Giant")
	if got := names(g, g.Library(1)); !slices.Equal(got, []string{"Grizzly Bears", "Serra Angel"}) {
		t.Errorf("Library(1) = %v, want Grizzly Bears under Serra Angel", got)
	}
}

func TestProteusStaffPutsTheWholeLibraryBackWithNoCreatureCardInIt(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, staffStart(0, model.StepPrecombatMain, []string{"Island", "Forest"}, []string{"Serra Angel"}))

	if err := activateStaff(t, g, 0); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Library(0)); len(got) != 2 {
		t.Errorf("Library(0) = %v, want both cards", got)
	}
	if got := g.Permanents(0); len(got) != 4 {
		t.Errorf("Permanents(0) = %v, want the three Islands and Proteus Staff", names(g, got))
	}
}

func TestProteusStaffIsActivatedOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, staffStart(1, model.StepUpkeep, []string{"Hill Giant"}, []string{"Serra Angel"}))

	if err := activateStaff(t, g, 1); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() in your upkeep = %v, want %v", err, engine.ErrCantActivateNow)
	}
}
