package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// stationedStart has the Spacecraft with that many charge counters on player 0's battlefield, then the creatures.
func stationedStart(spacecraft string, charge int, creatures ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: spacecraft, Counters: model.CountersOf(model.CounterKindCharge, charge)}},
	}
	s.Battlefield = append(s.Battlefield, permanentsNamed(creatures...)...)
	return s
}

// assertStationedAt checks that the Spacecraft is a creature of that power and toughness with the keywords from its station symbol's number on, and not one below it.
func assertStationedAt(t *testing.T, spacecraft string, n int, pt [2]int, keywords ...model.Keyword) {
	t.Helper()

	below := mustPermanentNamed(t, mustGameAt(t, stationedStart(spacecraft, n-1)), 0, spacecraft)
	at := mustPermanentNamed(t, mustGameAt(t, stationedStart(spacecraft, n)), 0, spacecraft)
	if below.Types.Has(model.CardTypeCreature) || !at.Types.Has(model.CardTypeCreature) {
		t.Errorf("%s is a creature at %d charge = %t, at %d = %t, want false, true", spacecraft, n-1, below.Types.Has(model.CardTypeCreature), n, at.Types.Has(model.CardTypeCreature))
	}
	if got := [2]int{at.Power, at.Toughness}; got != pt {
		t.Errorf("%s is %v, want %v", spacecraft, got, pt)
	}
	for _, k := range keywords {
		if below.Keywords.Has(k) || !at.Keywords.Has(k) {
			t.Errorf("%s has keyword %v at %d charge = %t, at %d = %t, want false, true", spacecraft, k, n-1, below.Keywords.Has(k), n, at.Keywords.Has(k))
		}
	}
}
