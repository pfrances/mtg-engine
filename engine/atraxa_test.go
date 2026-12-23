package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAtraxaProliferatesTheToxicPoisonOfAnOpponent plays a turn of a Commander game: player 0 casts Atraxa, Praetors' Voice from the command zone,
// attacks player 1 with Pestilent Syphoner, whose toxic 1 gives them a poison counter (702.164c), and Atraxa's ability triggers at the beginning of player 0's end step (603.2b)
// and proliferates as it resolves (701.34a), giving player 1 a second poison counter.
func TestAtraxaProliferatesTheToxicPoisonOfAnOpponent(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")
	for _, c := range atraxaCost() {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastCommander(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastCommander(0, Atraxa) returned unexpected error: %v", err)
	}
	passAll(g) // Atraxa resolves
	if got := permanentNames(g, 0); len(got) != 2 {
		t.Fatalf("Permanents(0) = %q, want Pestilent Syphoner and Atraxa", got)
	}

	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: syphoner, Defender: 1})
	mustPassUntil(t, g, 1, model.StepEnd)

	if got := g.PoisonCounters(1); got != 1 {
		t.Fatalf("PoisonCounters(1) after combat = %d, want 1", got)
	}
	if got := names(g, g.Stack()); len(got) != 1 || got[0] != atraxa {
		t.Fatalf("Stack() as player 0's end step begins = %q, want Atraxa's ability", got)
	}

	passAll(g) // Atraxa's ability resolves

	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) after Atraxa proliferated = %d, want 2", got)
	}
	for _, p := range []model.PlayerID{0, 2, 3} {
		if got := g.PoisonCounters(p); got != 0 {
			t.Errorf("PoisonCounters(%d) = %d, want 0", p, got)
		}
	}
}
