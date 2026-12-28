package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestOnTheShouldersOfGiantsGivesHistoricCreaturesYouControlFlying checks "Historic creatures you control have flying.".
func TestOnTheShouldersOfGiantsGivesHistoricCreaturesYouControlFlying(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: append(permanentsNamed("On the Shoulders of Giants", "Commander William Riker", "Reclamation Specialist", "Grizzly Bears"),
			engine.Permanent{Card: "Commander William Riker", Owner: 1, EnteredUnder: 1}),
	})

	for _, c := range []struct {
		player model.PlayerID
		name   string
		flies  bool
	}{{0, "Commander William Riker", true}, {0, "Reclamation Specialist", true}, {0, "Grizzly Bears", false}, {1, "Commander William Riker", false}} {
		if got := mustPermanentNamed(t, g, c.player, c.name).Keywords.Has(model.KeywordFlying); got != c.flies {
			t.Errorf("player %d's %s flies = %t, want %t", c.player, c.name, got, c.flies)
		}
	}
}
