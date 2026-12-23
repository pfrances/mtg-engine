package engine

import (
	"testing"

	"mtg-engine/engine/internal/leaving"
	"mtg-engine/model"
)

// TestRule800_4a_AllOfLeavingIsOneBatchEvenWithNoBracketAroundIt checks 800.4a, 800.4c: the objects a player owns leave the game with them, then the game settles, so the Grizzly Bears
// player 0's Control Magic took go back to player 1 and aren't exiled as if a player who left still controlled them. The one caller of [leaving.Leave] is inside the state-based actions' bracket,
// so no act reaches it with none around it, and only a direct call tells whether it is a batch of its own (#121).
func TestRule800_4a_AllOfLeavingIsOneBatchEvenWithNoBracketAroundIt(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	controlMagic := PutOntoBattlefield(g, 0, "Control Magic")
	if !Attach(g, controlMagic, bears) || g.controller(bears) != 0 {
		t.Fatalf("Attach(Control Magic, Grizzly Bears) = true and controller(Grizzly Bears) = 0, want both: player 0 controls the Bears with it")
	}

	leaving.Leave((*leavingPort)(g), []model.PlayerID{0})

	if g.objects.Object(bears).Zone != model.ZoneBattlefield || g.controller(bears) != 1 {
		t.Errorf("Grizzly Bears are in zone %v under player %d after player 0 left, want the battlefield, under player 1: Control Magic left with player 0 before the game settled", g.objects.Object(bears).Zone, g.controller(bears))
	}
}

// TestRule603_10a_WhatLeavesWithItsOwnerSeesTheRestLeaveEvenWithNoBracketAroundIt checks 800.4a, 603.10a: player 1 took player 0's Luminous Phantom and Grizzly Bears with Control Magic,
// and player 0 leaves the game: the two leave together, so the Phantom sees the Bears leave and player 1's ability waits. Reached directly, as above.
func TestRule603_10a_WhatLeavesWithItsOwnerSeesTheRestLeaveEvenWithNoBracketAroundIt(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 3)
	PutInGraveyard(g, 0, "Lunarch Veteran")
	AddMana(g, 0, model.ColorWhite)
	AddMana(g, 0, model.ColorWhite)
	disturb := CastWay{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindDisturb, Form: model.FormBackFace}
	if err := g.CastSpell(0, g.Graveyard(0)[0], CastChoices{Way: disturb}); err != nil {
		t.Fatalf("CastSpell(Lunarch Veteran for its disturb cost) returned unexpected error: %v", err)
	}
	for range 3 {
		g.PassPriority()
	}
	phantom := g.Permanents(0)[0]
	for _, id := range []model.ObjectID{phantom, PutOntoBattlefield(g, 0, "Grizzly Bears")} {
		if !Attach(g, PutOntoBattlefield(g, 1, "Control Magic"), id) {
			t.Fatalf("Attach(Control Magic, %s) = false, want true", g.Name(id))
		}
	}

	leaving.Leave((*leavingPort)(g), []model.PlayerID{0})

	if got := g.triggers.WaitingCount(); got != 1 {
		t.Errorf("%d abilities wait after player 0 left, want 1: the Luminous Phantom saw the Grizzly Bears leave with it", got)
	}
}
