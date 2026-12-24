package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestKtingaGivesFlyingToOneOrTwoKlingonsAndWarriorsAsItEnters checks "Whenever this Spacecraft enters or attacks, one or two target Klingons and/or Warriors you
// control gain flying until end of turn.", as it enters.
func TestKtingaGivesFlyingToOneOrTwoKlingonsAndWarriorsAsItEnters(t *testing.T) {
	t.Parallel()

	s := spellStart("K't'inga-Class Battle Cruiser", []string{"Forest", "Forest", "Forest"}, permanentsNamed("Ferocious Colonist", "Professional Face-Breaker", "Grizzly Bears")...)
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	for name, want := range map[string]bool{"Ferocious Colonist": true, "Professional Face-Breaker": true, "Grizzly Bears": false} {
		if got := mustPermanentNamed(t, g, 0, name).Keywords.Has(model.KeywordFlying); got != want {
			t.Errorf("%s has flying = %t, want %t", name, got, want)
		}
	}
}

// TestKtingaGivesFlyingAsItAttacks checks "or attacks", once stationed.
func TestKtingaGivesFlyingAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, stationedStart("K't'inga-Class Battle Cruiser", 4, "Ferocious Colonist"))

	mustAttackPlayerOne(t, g, g.Permanents(0)[0])

	if !mustPermanentNamed(t, g, 0, "Ferocious Colonist").Keywords.Has(model.KeywordFlying) {
		t.Error("Ferocious Colonist hasn't flying after the Spacecraft attacked")
	}
}

// TestKtingaIsAFlyingCreatureAtFourCharge checks "4+ | Flying".
func TestKtingaIsAFlyingCreatureAtFourCharge(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "K't'inga-Class Battle Cruiser", 4, [2]int{5, 5}, model.KeywordFlying)
}
