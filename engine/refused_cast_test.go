package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule734_2_APlayerRetainsPriorityAfterARefusedCastThatSacrificedATreasure checks 734.2, 117.5: the player who sacrificed a Treasure for a cast and stopped
// has priority again, so the token is no longer in their graveyard (704.5d), and the observer is told of the sacrifice.
func TestRule734_2_APlayerRetainsPriorityAfterARefusedCastThatSacrificedATreasure(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Forest"})
	s.Players[0].Hand = []string{"Grizzly Bears"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, model.TreasureToken()), Chooser: activating(treasureName), Observer: o}, s)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)

	err := g.CastSpell(0, inHand(t, g, 0, "Grizzly Bears"), engine.CastChoices{})

	if !errors.Is(err, engine.ErrNotReversed) {
		t.Fatalf("CastSpell(0, Grizzly Bears) error = %v, want %v", err, engine.ErrNotReversed)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want the Treasure token gone", names(g, got))
	}
	if !slices.ContainsFunc(o.events(), func(e model.Event) bool { _, ok := e.(model.Sacrificed); return ok }) {
		t.Errorf("observer was told %v, want the Treasure's sacrifice", o.events())
	}
}
