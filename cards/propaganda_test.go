package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// attackController has player 0's Grizzly Bears attack player 1, who controls the card, with this many Forests to pay with, and returns what the declaration did.
func attackController(t *testing.T, card string, forests int) error {
	t.Helper()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: card, Owner: 1, EnteredUnder: 1}},
	}
	for range forests {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	}
	g := mustGameAt(t, s)
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	return g.DeclareAttackers(0, []model.Attack{{Attacker: g.Permanents(0)[0], Defender: 1}})
}

func TestPropagandaAsksTwoForEachAttacker(t *testing.T) {
	t.Parallel()

	if err := attackController(t, "Propaganda", 1); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) with one Forest = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if err := attackController(t, "Propaganda", 2); err != nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) with two Forests returned unexpected error: %v", err)
	}
}
