package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestSeveredLegionCantBeBlockedByANonblackNonartifactCreature(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Severed Legion"}, []string{"Grizzly Bears", "Severed Legion"})

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: blockers[0], Attacker: attackers[0]}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Grizzly Bears) error = %v, want %v", err, engine.ErrCantBlock)
	}
	mustDeclareBlockers(t, g, model.Block{Blocker: blockers[1], Attacker: attackers[0]})
}
