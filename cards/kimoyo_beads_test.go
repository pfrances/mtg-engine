package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	avBead            = "AV Bead — Draw a card."
	communicationBead = "Communication Bead — Create two 1/1 white Soldier creature tokens."
	primeBead         = "Prime Bead — You gain 3 life. Exile this artifact, then return it to the battlefield under its owner's control."
)

// kimoyoStart is a precombat main phase of player 0's turn 3 with a Kimoyo Beads of the owner that player 0 controls, and libraries for a few turns.
func kimoyoStart(owner model.PlayerID) engine.Start {
	s := mainPhase(nil, engine.Permanent{Card: "Kimoyo Beads", Owner: owner, EnteredUnder: 0})
	for i := range s.Players {
		s.Players[i].Library = engine.NewLibrary("Forest", "Island", "Forest", "Island", "Forest", "Island", "Forest", "Island", "Forest", "Island")
	}
	return s
}

// mustResolveEndStep passes to the end step of the turn and resolves what triggers there.
func mustResolveEndStep(t *testing.T, g *engine.Game, turn int) {
	t.Helper()

	mustPassTo(t, g, turn, model.StepEnd)
	mustResolveStack(t, g)
}

// TestKimoyoBeadsChoosesEachModeOnce checks "At the beginning of your end step, choose one that hasn't been chosen": nothing at the opponent's end step, one mode fewer
// at each of yours, and all three again for the object the Prime Bead returns (400.7).
func TestKimoyoBeadsChoosesEachModeOnce(t *testing.T) {
	t.Parallel()

	chooser := &recordingModes{}
	g := mustGameChoosingAt(t, chooser, kimoyoStart(0))
	beads := mustPermanentNamed(t, g, 0, "Kimoyo Beads").ID

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	hand := len(g.Hand(0))
	mustResolveEndStep(t, g, 3)
	if got := len(g.Hand(0)); got != hand+1 {
		t.Errorf("cards in hand after the AV Bead = %d, want %d", got, hand+1)
	}
	mustResolveEndStep(t, g, 4)
	mustResolveEndStep(t, g, 5)
	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Kimoyo Beads", "Soldier Token", "Soldier Token"}) {
		t.Errorf("permanents after the Communication Bead = %v, want the Beads and two Soldier tokens", got)
	}
	mustResolveEndStep(t, g, 7)
	if got := mustPlayer(t, g, 0).Life; got != 23 {
		t.Errorf("life after the Prime Bead = %d, want 23", got)
	}
	returned := mustPermanentNamed(t, g, 0, "Kimoyo Beads").ID
	if returned == beads {
		t.Errorf("the Beads are still object %d, want them exiled then returned", beads)
	}
	mustResolveEndStep(t, g, 9)

	all := []string{avBead, communicationBead, primeBead}
	want := [][]string{all, {communicationBead, primeBead}, all} // on turn 7 the Prime Bead, the only one left, is chosen without asking
	if !slices.EqualFunc(chooser.offered, want, slices.Equal) {
		t.Errorf("modes offered = %q, want %q", chooser.offered, want)
	}
}

// TestKimoyoBeadsReturnUnderTheirOwnersControl checks "return it to the battlefield under its owner's control".
func TestKimoyoBeadsReturnUnderTheirOwnersControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, kimoyoStart(1))
	mustResolveEndStep(t, g, 3)
	mustResolveEndStep(t, g, 5)
	mustResolveEndStep(t, g, 7)

	mustPermanentNamed(t, g, 1, "Kimoyo Beads")
}
