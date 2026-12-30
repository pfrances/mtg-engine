package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSarkhanCreatesATreasureForBeholdingADragon checks "When Sarkhan enters, you may behold a Dragon. If you do, create a Treasure token.": a Dragon you control
// or a Dragon card in your hand (701.4a).
func TestSarkhanCreatesATreasureForBeholdingADragon(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		hand      []string
		others    []engine.Permanent
		chooser   engine.Chooser
		treasures int
	}{
		{name: "a_Dragon_you_control", others: permanentsNamed("Rapacious Dragon"), treasures: 1},
		{name: "a_Dragon_card_in_hand", hand: []string{"Rapacious Dragon"}, treasures: 1},
		{name: "declined", hand: []string{"Rapacious Dragon"}, chooser: decliner{declined: []model.Action{model.ActionReveal}}},
		{name: "an_opponents_Dragon", hand: []string{"Hill Giant"}, others: opponents("Rapacious Dragon")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, mainPhase(append([]string{"Sarkhan, Dragon Ascendant"}, tc.hand...), append(lands("Mountain", 2), tc.others...)...))

			mustCastFromHandAndResolve(t, g)

			if got := countNamed(g, 0, "Treasure Token"); got != tc.treasures {
				t.Errorf("Treasure tokens = %d, want %d", got, tc.treasures)
			}
		})
	}
}

// TestSarkhanBecomesAFlyingDragonAsADragonOfItsControllerEnters checks "Whenever a Dragon you control enters, put a +1/+1 counter on Sarkhan. Until end of turn,
// Sarkhan becomes a Dragon in addition to his other types and gains flying.".
func TestSarkhanBecomesAFlyingDragonAsADragonOfItsControllerEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		caster  model.PlayerID
		card    string
		becomes bool
	}{
		{name: "your_Dragon", card: "Rapacious Dragon", becomes: true},
		{name: "a_creature_that_is_no_Dragon", card: "Hill Giant"},
		{name: "an_opponents_Dragon", caster: 1, card: "Rapacious Dragon"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", 5), engine.Permanent{Card: "Sarkhan, Dragon Ascendant"})
			permanents = append(permanents, opponents("Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			o := mustPermanentNamed(t, g, 0, "Sarkhan, Dragon Ascendant")
			if got := o.Counters.Of(model.CounterKindPlusOnePlusOne) == 1; got != tc.becomes {
				t.Errorf("+1/+1 counter = %t, want %t", got, tc.becomes)
			}
			if o.Subtypes.Has("Dragon") != tc.becomes || o.Keywords.Has(model.KeywordFlying) != tc.becomes || !o.Subtypes.Has("Druid") {
				t.Errorf("Sarkhan's types and flying don't match becoming a Dragon in addition %t", tc.becomes)
			}
		})
	}
}

// TestSarkhanIsNoLongerAFlyingDragonOnTheNextTurn checks "Until end of turn".
func TestSarkhanIsNoLongerAFlyingDragonOnTheNextTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Rapacious Dragon"}, append(lands("Mountain", 5), engine.Permanent{Card: "Sarkhan, Dragon Ascendant"})...))
	mustCastFromHandAndResolve(t, g)

	mustPassTo(t, g, g.Turn()+1, model.StepPrecombatMain)

	o := mustPermanentNamed(t, g, 0, "Sarkhan, Dragon Ascendant")
	if o.Subtypes.Has("Dragon") || o.Keywords.Has(model.KeywordFlying) {
		t.Error("Sarkhan is still a flying Dragon on the next turn")
	}
}
