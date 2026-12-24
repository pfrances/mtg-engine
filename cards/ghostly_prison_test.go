package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

func TestGhostlyPrisonAsksTwoForEachAttacker(t *testing.T) {
	t.Parallel()

	if err := attackController(t, "Ghostly Prison", 1); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) with one Forest = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if err := attackController(t, "Ghostly Prison", 2); err != nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) with two Forests returned unexpected error: %v", err)
	}
}
