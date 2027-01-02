package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// griffinStart is a start of player 0's main phase with Tethered Griffin and the other permanents on the battlefield.
func griffinStart(others ...engine.Permanent) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: append([]engine.Permanent{{Card: "Tethered Griffin"}}, others...),
	}
}

func TestTetheredGriffinIsSacrificedByAControllerWithNoEnchantment(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, griffinStart())
	if got := names(g, g.Stack()); len(got) != 1 {
		t.Fatalf("Stack() = %v, want Tethered Griffin's ability", got)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Tethered Griffin"}) {
		t.Errorf("Graveyard(0) = %v, want Tethered Griffin", got)
	}
}

func TestTetheredGriffinStaysWhileItsControllerControlsAnEnchantment(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, griffinStart(engine.Permanent{Card: "Glorious Anthem"}))
	passRound(t, g)

	if len(g.Stack()) != 0 {
		t.Errorf("Stack() = %v, want it empty", names(g, g.Stack()))
	}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Tethered Griffin", "Glorious Anthem"}) {
		t.Errorf("Permanents(0) = %v, want Tethered Griffin and Glorious Anthem", got)
	}
}
