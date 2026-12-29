package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRipjawRaptorDrawsOnceForDamageDealtAtOneTime checks enrage, "Whenever this creature is dealt damage, draw a card.": two blockers deal it damage at once (510.2).
func TestRipjawRaptorDrawsOnceForDamageDealtAtOneTime(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Grizzly Bears", "Grizzly Bears"), "Ripjaw Raptor")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker, blockers := g.Permanents(0)[0], g.Permanents(1)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 1})
	passRound(g)
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attacker}, engine.Block{Blocker: blockers[1], Attacker: attacker})

	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustResolveStack(t, g)

	if got := handSize(g); got != 1 {
		t.Errorf("cards drawn = %d, want 1", got)
	}
}
