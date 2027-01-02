package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule117_3d_OnlyThePlayerWithPriorityPasses checks 117.3d: the player who has priority passes it, and a pass of anyone else is refused,
// by [engine.Game.PassPriority] as by [engine.Game.Perform], and changes nothing; so is one of a player who has left the game (800.4), of nobody or after the end (104.1).
func TestRule117_3d_OnlyThePlayerWithPriorityPasses(t *testing.T) {
	t.Parallel()

	start := startInMainPhase()
	start.Players = append(start.Players, engine.PlayerStart{Life: 20})
	g := mustStartAt(t, engine.Config{}, start)
	pass := func(p model.PlayerID) []error {
		return []error{g.PassPriority(p), g.Perform(p, engine.Action{Kind: engine.ActionKindPass})}
	}
	refused := func(p model.PlayerID, want error) {
		t.Helper()

		for i, err := range pass(p) {
			if !errors.Is(err, want) {
				t.Errorf("pass %d of player %d: error = %v, want %v", i, p, err, want)
			}
		}
	}

	refused(1, engine.ErrNoPriority)
	refused(3, engine.ErrUnknownPlayer)
	mustPass(t, g, 0)
	refused(0, engine.ErrNoPriority)
	if err := g.Perform(1, engine.Action{Kind: engine.ActionKindPass}); err != nil {
		t.Fatalf("Perform(1, pass) returned unexpected error: %v", err)
	}
	if err := g.Concede(2); err != nil {
		t.Fatalf("Concede(2) returned unexpected error: %v", err)
	}
	refused(2, engine.ErrLeftGame)
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}
	refused(0, engine.ErrGameOver)
}

// TestRule508_1_NobodyPassesWhileAttackersAreDeclared checks 508.1, 117.3d: no player has priority until the active player has declared their attackers,
// so neither player's pass is accepted, and the step goes on.
func TestRule508_1_NobodyPassesWhileAttackersAreDeclared(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(engine.Permanent{Card: "Grizzly Bears"}))
	passAll(t, g) // precombat main
	passAll(t, g) // beginning of combat

	for p := range model.PlayerID(2) {
		if err := g.PassPriority(p); !errors.Is(err, engine.ErrNoPriority) {
			t.Errorf("PassPriority(%d) error = %v, want %v", p, err, engine.ErrNoPriority)
		}
	}
	if q, ok := g.Question(); !ok || q.Kind != engine.QuestionKindAttackers {
		t.Errorf("Question() = %+v, %t, want the attackers still to be declared", q, ok)
	}
}
