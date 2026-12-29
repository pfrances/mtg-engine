package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUSSPrometheusStationed checks "4+ | Flying", with its power and toughness box.
func TestUSSPrometheusStationed(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "U.S.S. Prometheus, Prototype", 4, [2]int{6, 6}, model.KeywordFlying)
}

// TestUSSPrometheusDealsThatMuchDamageToEachOtherOpponent checks "8+ | Multivector Assault Mode — Whenever U.S.S. Prometheus deals combat damage to an opponent, it deals that much damage to each other opponent.".
func TestUSSPrometheusDealsThatMuchDamageToEachOtherOpponent(t *testing.T) {
	t.Parallel()

	for charge, want := range map[int]int{7: 20, 8: 14} {
		s := stationedStart("U.S.S. Prometheus, Prototype", charge)
		s.Players = append(s.Players, engine.PlayerStart{Life: 20}, engine.PlayerStart{Life: 20})
		g := mustGameAt(t, s)

		mustAttackWithFirstAndResolve(t, g)
		mustPassTo(t, g, 3, model.StepEndOfCombat)

		got := [4]int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life, mustPlayer(t, g, 2).Life, mustPlayer(t, g, 3).Life}
		if want := [4]int{20, 14, want, want}; got != want {
			t.Errorf("with %d charge counters, lives = %v, want %v", charge, got, want)
		}
	}
}
