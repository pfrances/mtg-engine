package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDragonstormGlobeHasYourDragonsEnterWithACounter checks "Each Dragon you control enters with an additional +1/+1 counter on it.".
func TestDragonstormGlobeHasYourDragonsEnterWithACounter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caster   model.PlayerID
		card     string
		counters int
	}{
		{name: "your_Dragon", card: "Rapacious Dragon", counters: 1},
		{name: "your_changeling", card: "Taurean Mauler", counters: 1},
		{name: "a_creature_that_is_no_Dragon", card: "Hill Giant"},
		{name: "an_opponents_Dragon", caster: 1, card: "Rapacious Dragon"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", 5), engine.Permanent{Card: "Dragonstorm Globe"})
			permanents = append(permanents, opponents("Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, tc.caster, tc.card).Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("+1/+1 counters = %d, want %d", got, tc.counters)
			}
		})
	}
}

// TestDragonstormGlobeAddsOneManaOfAnyColor checks "{T}: Add one mana of any color.", for a spell that is no Dragon's.
func TestDragonstormGlobeAddsOneManaOfAnyColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Lightning Bolt", nil, engine.Permanent{Card: "Dragonstorm Globe"}))

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
}
