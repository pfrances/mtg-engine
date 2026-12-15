package engine

import "testing"

// TestRule800_4a_AllOfLeavingIsOneBatchEvenWithNoBracketAroundIt checks 800.4a, 800.4c: the objects a player owns leave the game with them, then the game settles, so the Grizzly Bears
// player 0's Control Magic took go back to player 1 and aren't exiled as if a player who left still controlled them. The one caller of [stateBasedActions.leave] is inside the state-based actions' bracket,
// so no act reaches it with none around it, and only a direct call tells whether it is a batch of its own (#121).
func TestRule800_4a_AllOfLeavingIsOneBatchEvenWithNoBracketAroundIt(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	controlMagic := PutOntoBattlefield(g, 0, "Control Magic")
	if !Attach(g, controlMagic, bears) || g.controller(bears) != 0 {
		t.Fatalf("Attach(Control Magic, Grizzly Bears) = true and controller(Grizzly Bears) = 0, want both: player 0 controls the Bears with it")
	}

	g.sba.leave((*stateBasedActionsPort)(g), 0)

	if g.objects.Object(bears).Zone != zoneBattlefield || g.controller(bears) != 1 {
		t.Errorf("Grizzly Bears are in zone %v under player %d after player 0 left, want the battlefield, under player 1: Control Magic left with player 0 before the game settled", g.objects.Object(bears).Zone, g.controller(bears))
	}
}
