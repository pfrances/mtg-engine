package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPersistReturnsANonlegendaryCreatureCardWithAMinusCounter checks "Return target nonlegendary creature card from your graveyard to the battlefield with a -1/-1 counter on it.".
func TestPersistReturnsANonlegendaryCreatureCardWithAMinusCounter(t *testing.T) {
	t.Parallel()

	start := mainPhase([]string{"Persist"}, permanentsNamed("Swamp", "Swamp")...)
	start.Players[0].Graveyard = []string{"Hill Giant", "Reya Dawnbringer"}
	g := mustGameAt(t, start)
	giant, reya := g.Graveyard(0)[0], g.Graveyard(0)[1]

	err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(reya)}}})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Persist) on a legendary card error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	mustCast(t, g, "Persist", model.TargetObject(giant))
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Hill Giant"); got.Power != 2 || got.Toughness != 2 {
		t.Errorf("Hill Giant is %d/%d, want 2/2", got.Power, got.Toughness)
	}
}
