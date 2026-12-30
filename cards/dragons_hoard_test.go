package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDragonsHoardGetsAGoldCounterAsADragonOfItsControllerEnters checks "Whenever a Dragon you control enters, put a gold counter on this artifact.".
func TestDragonsHoardGetsAGoldCounterAsADragonOfItsControllerEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caster   model.PlayerID
		card     string
		counters int
	}{
		{name: "your_Dragon", card: "Rapacious Dragon", counters: 1},
		{name: "a_creature_that_is_no_Dragon", card: "Hill Giant"},
		{name: "an_opponents_Dragon", caster: 1, card: "Rapacious Dragon"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", 5), engine.Permanent{Card: "Dragon's Hoard"})
			permanents = append(permanents, opponents("Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 0, "Dragon's Hoard").Counters.Of(model.CounterKindGold); got != tc.counters {
				t.Errorf("gold counters = %d, want %d", got, tc.counters)
			}
		})
	}
}

// TestDragonsHoardDrawsByTappingAndRemovingAGoldCounter checks "{T}, Remove a gold counter from this artifact: Draw a card.".
func TestDragonsHoardDrawsByTappingAndRemovingAGoldCounter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Dragon's Hoard", Counters: model.CountersOf(model.CounterKindGold, 2)}))

	mustActivateAndResolve(t, g, "Dragon's Hoard", 1)

	if got := mustPermanentNamed(t, g, 0, "Dragon's Hoard"); got.Counters.Of(model.CounterKindGold) != 1 || !got.Tapped || handSize(g) != 1 {
		t.Errorf("gold counters = %d, tapped = %t and hand = %d, want 1, true and 1", got.Counters.Of(model.CounterKindGold), got.Tapped, handSize(g))
	}
}

// TestDragonsHoardCantDrawTappedOrWithoutACounter checks the two halves of the cost.
func TestDragonsHoardCantDrawTappedOrWithoutACounter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		hoard engine.Permanent
	}{
		{name: "tapped", hoard: engine.Permanent{Card: "Dragon's Hoard", Counters: model.CountersOf(model.CounterKindGold, 2), Tapped: true}},
		{name: "without_a_counter", hoard: engine.Permanent{Card: "Dragon's Hoard"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, tc.hoard))

			assertCantActivate(t, g, "Dragon's Hoard", 1, engine.CastChoices{})
		})
	}
}

// TestDragonsHoardAddsOneManaOfAnyColor checks "{T}: Add one mana of any color.", for a spell that is no Dragon's.
func TestDragonsHoardAddsOneManaOfAnyColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Lightning Bolt", nil, engine.Permanent{Card: "Dragon's Hoard"}))

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
}
