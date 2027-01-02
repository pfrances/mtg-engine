package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_2c_TheDamageEventSaysWhetherItIsTheFirstAPlayerIsDealtThisTurn checks that damage dealt to a player tells whether they had been dealt damage this turn:
// player 0 casts two Lightning Strikes at player 1.
func TestRule603_2c_TheDamageEventSaysWhetherItIsTheFirstAPlayerIsDealtThisTurn(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"})
	s.Players[0].Hand = []string{lightningStrike, lightningStrike}
	g := mustStartAt(t, engine.Config{Observer: o, Catalog: mustCatalog(t, lightningStrikeCard())}, s)

	for range 2 {
		castStrike(t, g)
		passRound(t, g)
	}

	var first []bool
	for _, e := range o.events() {
		if dealt, ok := e.(model.DamageDealt); ok {
			first = append(first, dealt.First)
		}
	}
	if want := []bool{true, false}; !slices.Equal(first, want) {
		t.Errorf("First of the damage dealt to player 1 = %v, want %v", first, want)
	}
}
