package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// jefferiesStart is a start of player 0's main phase with the Tube, four Islands and the permanents, and a Forest in their hand over an Island in their library.
func jefferiesStart(permanents ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: permanentsNamed("Jefferies Tube", "Island", "Island", "Island", "Island"),
	}
	s.Battlefield = append(s.Battlefield, permanentsNamed(permanents...)...)
	return s
}

// mustActivateTube has player 0 activate the ability of the Tube, on the permanents it targets, and resolves it.
func mustActivateTube(t *testing.T, g *engine.Game, ability int, targets ...model.ObjectID) {
	t.Helper()

	tube := mustPermanentNamed(t, g, 0, "Jefferies Tube").ID
	choices := engine.CastChoices{}
	for _, target := range targets {
		choices.Targets = append(choices.Targets, []model.Target{model.TargetObject(target)})
	}
	if err := g.ActivateAbility(0, tube, ability, choices); err != nil {
		t.Fatalf("ActivateAbility(%d) returned unexpected error: %v", ability, err)
	}
	mustResolveStack(t, g)
}

// TestJefferiesTubeChargesAnArtifact checks "{2}, {T}: Put two charge counters on target artifact.".
func TestJefferiesTubeChargesAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, jefferiesStart("Sol Ring"))

	mustActivateTube(t, g, 0, mustPermanentNamed(t, g, 0, "Sol Ring").ID)
	if got := mustPermanentNamed(t, g, 0, "Sol Ring").Counters.Of(model.CounterKindCharge); got != 2 {
		t.Errorf("Sol Ring has %d charge counters, want 2", got)
	}
}

// TestJefferiesTubeMakesACreatureUnblockable checks "{3}, {T}: Target creature you control can't be blocked this turn.".
func TestJefferiesTubeMakesACreatureUnblockable(t *testing.T) {
	t.Parallel()

	s := jefferiesStart("Grizzly Bears")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)

	mustActivateTube(t, g, 1, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	passRound(t, g) // declare attackers
	err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Hill Giant").ID, Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID}})
	if err == nil {
		t.Error("DeclareBlockers() returned no error, want one")
	}
}

// TestJefferiesTubeDrawsAndPutsALandTapped checks "{4}, {T}: Draw a card. You may put a land card from your hand onto the battlefield tapped.".
func TestJefferiesTubeDrawsAndPutsALandTapped(t *testing.T) {
	t.Parallel()

	var asked [][2]int
	g := mustGameChoosingAt(t, takingMost{asked: &asked}, jefferiesStart())

	mustActivateTube(t, g, 2)
	if !mustPermanentNamed(t, g, 0, "Forest").Tapped {
		t.Error("Forest is untapped, want tapped")
	}
	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
