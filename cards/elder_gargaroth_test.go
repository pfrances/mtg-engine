package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestElderGargarothChoosesAsItAttacksOrBlocks checks "Whenever this creature attacks or blocks, choose one": the default chooser takes the first mode, a Beast.
func TestElderGargarothChoosesAsItAttacksOrBlocks(t *testing.T) {
	t.Parallel()

	attacking := mustGameAt(t, mainPhase(nil, permanentsNamed("Elder Gargaroth")...))
	mustAttackWithFirstAndResolve(t, attacking)
	if got := permanentsCount(attacking, "Beast Token"); got != 1 {
		t.Errorf("Beast tokens as it attacked = %d, want 1", got)
	}

	blocking, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{"Elder Gargaroth"})
	mustDeclareBlockers(t, blocking, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, blocking)
	if got := len(blocking.Permanents(model.PlayerID(1))); got != 2 {
		t.Errorf("permanents of player 1 as it blocked = %d, want 2", got)
	}
}
