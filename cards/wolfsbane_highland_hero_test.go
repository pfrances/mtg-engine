package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestWolfsbaneGetsPlusTwoPlusTwoOnlyOnceEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Forest"}}, 6), engine.Permanent{Card: "Wolfsbane, Highland Hero"}),
	})
	wolfsbane := mustPermanentNamed(t, g, 0, "Wolfsbane, Highland Hero").ID
	activate := func() error { return g.ActivateAbility(0, wolfsbane, 0, engine.CastChoices{}) }
	if err := activate(); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if err := activate(); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() a second time = %v, want %v", err, engine.ErrCantActivateNow)
	}
	if power, toughness := mustObject(t, g, wolfsbane).Power, mustObject(t, g, wolfsbane).Toughness; power != 4 || toughness != 4 {
		t.Errorf("Wolfsbane = %d/%d, want 4/4", power, toughness)
	}
}
