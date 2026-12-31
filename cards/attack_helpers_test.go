package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustPassToBlocks has player 0's creatures of those names attack player 1 this turn, and passes until the declare blockers step, everything it triggered resolved.
func mustPassToBlocks(t *testing.T, g *engine.Game, creatures ...string) {
	t.Helper()

	attacks := make([]model.Attack, len(creatures))
	for i, name := range creatures {
		attacks[i] = model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1}
	}
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, attacks...)
	mustResolveStack(t, g)
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
}
