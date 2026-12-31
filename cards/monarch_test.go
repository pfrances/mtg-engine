package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// monarchStart is player 0's main phase of turn 3, with the hand and the battlefield, among two players who each have a library to draw from.
func monarchStart(hand []string, battlefield ...engine.Permanent) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: battlefield,
	}
}

// theirs is the permanents of player 1.
func theirs(names ...string) []engine.Permanent {
	out := permanentsNamed(names...)
	for i := range out {
		out[i].Owner, out[i].EnteredUnder = 1, 1
	}
	return out
}

func wantMonarch(t *testing.T, g *engine.Game, want model.PlayerID) {
	t.Helper()

	if got, ok := g.Monarch(); !ok || got != want {
		t.Errorf("Monarch() = %d, %t, want %d, true", got, ok, want)
	}
}

func wantNoMonarch(t *testing.T, g *engine.Game) {
	t.Helper()

	if got, ok := g.Monarch(); ok {
		t.Errorf("Monarch() = %d, true, want none", got)
	}
}
