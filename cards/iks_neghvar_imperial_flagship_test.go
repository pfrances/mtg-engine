package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNeghVarGivesKlingonsAndWarriorsVigilance checks "Klingons and Warriors you control have vigilance.".
func TestNeghVarGivesKlingonsAndWarriorsVigilance(t *testing.T) {
	t.Parallel()

	theirs := engine.Permanent{Card: "Ferocious Colonist", Owner: 1, EnteredUnder: 1}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: append(permanentsNamed("I.K.S. Negh'Var, Imperial Flagship", "Ferocious Colonist", "Professional Face-Breaker", "Grizzly Bears"), theirs),
	})

	for name, want := range map[string]bool{"Ferocious Colonist": true, "Professional Face-Breaker": true, "Grizzly Bears": false} {
		if got := mustPermanentNamed(t, g, 0, name).Keywords.Has(model.KeywordVigilance); got != want {
			t.Errorf("%s has vigilance = %t, want %t", name, got, want)
		}
	}
	if mustPermanentNamed(t, g, 1, "Ferocious Colonist").Keywords.Has(model.KeywordVigilance) {
		t.Errorf("an opponent's Ferocious Colonist has vigilance, want none")
	}
}

// TestNeghVarIsAFlyingVigilantCreatureAtTenCharge checks "10+ | Flying, vigilance" and "It's an artifact creature at 10+.".
func TestNeghVarIsAFlyingVigilantCreatureAtTenCharge(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "I.K.S. Negh'Var, Imperial Flagship", 10, [2]int{6, 6}, model.KeywordFlying, model.KeywordVigilance)
}
