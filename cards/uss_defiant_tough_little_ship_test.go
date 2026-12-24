package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDefiantToughLittleShipDestroysAnEnchantmentAsItEnters checks "When U.S.S. Defiant enters, destroy up to one target artifact or enchantment.".
func TestDefiantToughLittleShipDestroysAnEnchantmentAsItEnters(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"U.S.S. Defiant, Tough Little Ship"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Glorious Anthem", Owner: 1, EnteredUnder: 1}},
	}
	s.Battlefield = append(s.Battlefield, permanentsNamed("Island", "Island", "Island", "Island", "Island", "Island")...)
	g := mustGameChoosingAt(t, targeting{"Glorious Anthem"}, s)

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	if got, want := names(g, g.Graveyard(1)), []string{"Glorious Anthem"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestDefiantToughLittleShipFliesWithHexproofFromFiveChargeCounters checks its station symbol "5+: Flying, hexproof".
func TestDefiantToughLittleShipFliesWithHexproofFromFiveChargeCounters(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "U.S.S. Defiant, Tough Little Ship", 5, [2]int{7, 4}, model.KeywordFlying, model.KeywordHexproof)
}
