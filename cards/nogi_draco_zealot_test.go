package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNogiMakesDragonSpellsCostOneLess checks "Dragon spells you cast cost {1} less to cast.".
func TestNogiMakesDragonSpellsCostOneLess(t *testing.T) {
	t.Parallel()

	if got := genericCostWith(t, "Rapacious Dragon", permanentsNamed("Nogi, Draco-Zealot")...); got != 3 {
		t.Errorf("generic of Rapacious Dragon beside Nogi = %d, want 3", got)
	}
}

// TestNogiBecomesADragonAttackingWithThreeDragons checks "Whenever Nogi attacks, if you control three or more Dragons, until end of turn, Nogi becomes a Dragon
// with base power and toughness 5/5 and gains flying.".
func TestNogiBecomesADragonAttackingWithThreeDragons(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		others []engine.Permanent
		pt     [2]int
		dragon bool
	}{
		{name: "three_Dragons", others: permanentsNamed("Shimmer Dragon", "Rapacious Dragon", "Scourge of Valkas"), pt: [2]int{5, 5}, dragon: true},
		{name: "two_Dragons", others: permanentsNamed("Shimmer Dragon", "Rapacious Dragon"), pt: [2]int{3, 3}},
		{name: "an_opponents_third", others: append(permanentsNamed("Shimmer Dragon", "Rapacious Dragon"), opponents("Scourge of Valkas")...), pt: [2]int{3, 3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, with(tc.others, "Nogi, Draco-Zealot")...))

			mustAttackPlayerOne(t, g, mustPermanentNamed(t, g, 0, "Nogi, Draco-Zealot").ID)

			o := mustPermanentNamed(t, g, 0, "Nogi, Draco-Zealot")
			if got := [2]int{o.Power, o.Toughness}; got != tc.pt {
				t.Errorf("Nogi = %v, want %v", got, tc.pt)
			}
			if o.Subtypes.Has("Dragon") != tc.dragon || o.Subtypes.Has("Kobold") == tc.dragon || o.Keywords.Has(model.KeywordFlying) != tc.dragon {
				t.Errorf("Nogi's creature types and flying don't match becoming a Dragon %t", tc.dragon)
			}
		})
	}
}

// TestNogiIsNoLongerADragonOnTheNextTurn checks "until end of turn".
func TestNogiIsNoLongerADragonOnTheNextTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Nogi, Draco-Zealot", "Shimmer Dragon", "Rapacious Dragon", "Scourge of Valkas")...))
	mustAttackPlayerOne(t, g, g.Permanents(0)[0])

	mustPassTo(t, g, g.Turn()+1, model.StepPrecombatMain)

	o := mustPermanentNamed(t, g, 0, "Nogi, Draco-Zealot")
	if o.Power != 3 || o.Toughness != 3 || o.Subtypes.Has("Dragon") || o.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Nogi on the next turn = %d/%d, Dragon %t, want a 3/3 that is none", o.Power, o.Toughness, o.Subtypes.Has("Dragon"))
	}
}

// TestNogiStaysIfADragonDiesBeforeTheAbilityResolves checks the intervening "if", checked again as the ability resolves (603.4).
func TestNogiStaysIfADragonDiesBeforeTheAbilityResolves(t *testing.T) {
	t.Parallel()

	permanents := permanentsNamed("Nogi, Draco-Zealot", "Shimmer Dragon", "Rapacious Dragon", "Scourge of Valkas", "Mountain")
	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, permanents...))
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: g.Permanents(0)[0], Defender: 1})

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Rapacious Dragon").ID))
	mustResolveStack(t, g)

	if got := powerToughness(t, g, "Nogi, Draco-Zealot"); got != [2]int{3, 3} {
		t.Errorf("Nogi = %v, want 3/3", got)
	}
}
