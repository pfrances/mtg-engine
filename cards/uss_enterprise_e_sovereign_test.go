package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEnterpriseEDestroysTheTappedCreaturesAsItEnters checks "When U.S.S. Enterprise-E enters, destroy all tapped creatures.": whoever controls them, and
// no untapped one.
func TestEnterpriseEDestroysTheTappedCreaturesAsItEnters(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"U.S.S. Enterprise-E, Sovereign"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears", Tapped: true}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1, Tapped: true}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	}
	s.Battlefield = append(s.Battlefield, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains")...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Permanents(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
}

// TestEnterpriseEFliesWithVigilanceFromEightChargeCounters checks its station symbol "8+: Flying, vigilance".
func TestEnterpriseEFliesWithVigilanceFromEightChargeCounters(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "U.S.S. Enterprise-E, Sovereign", 8, [2]int{7, 7}, model.KeywordFlying, model.KeywordVigilance)
}
