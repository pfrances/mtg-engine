package engine_test

// Hope Charm: "Choose one — Target creature gains first strike until end of turn. / Target player gains 2 life. / Destroy target Aura."

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule700_2_HopeCharmGivesTargetPlayerTwoLife checks 700.2, 119.1: with its second mode, Hope Charm has the player it targets gain 2 life.
func TestRule700_2_HopeCharmGivesTargetPlayerTwoLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)

	mustCastWith(t, g, 0, "Hope Charm", engine.CastChoices{Modes: []int{1}, Targets: oneEach(model.TargetPlayer(1))}, model.ColorWhite)
	passAll(t, g)

	if got := g.Life(1); got != 42 {
		t.Errorf("Life(1) = %d, want 42 after Hope Charm", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: Hope Charm targeted player 1", got)
	}
}

// TestRule700_2_HopeCharmDestroysTargetAura checks 700.2, 701.8a: with its third mode, Hope Charm destroys the Aura it targets, Stop Cold on Grizzly Bears,
// and not the creature it enchants.
func TestRule700_2_HopeCharmDestroysTargetAura(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	stopCold := engine.PutOntoBattlefield(g, 0, "Stop Cold")
	if !engine.Attach(g, stopCold, bears) {
		t.Fatalf("Attach(Stop Cold, Grizzly Bears) = false, want true")
	}

	mustCastWith(t, g, 0, "Hope Charm", engine.CastChoices{Modes: []int{2}, Targets: oneEach(model.TargetObject(stopCold))}, model.ColorWhite)
	passAll(t, g)

	if controls(g, 0, stopCold) {
		t.Errorf("Stop Cold is on the battlefield after Hope Charm destroyed it, want it in the graveyard")
	}
	if !controls(g, 0, bears) {
		t.Errorf("Grizzly Bears is gone, want it on the battlefield: Hope Charm destroyed only the Aura")
	}
}
