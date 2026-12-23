package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLurrusOfTheDreamDenIsCastWithWhiteOrBlackForEachHybridSymbol checks Lurrus of the Dream-Den's mana cost, {1}{W/B}{W/B}: two white, two black or one of each pay its hybrid symbols,
// and a blue mana pays neither (107.4e).
func TestLurrusOfTheDreamDenIsCastWithWhiteOrBlackForEachHybridSymbol(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		lands []string
		want  error
	}{
		{name: "white", lands: []string{"Island", "Plains", "Plains"}},
		{name: "black", lands: []string{"Island", "Swamp", "Swamp"}},
		{name: "one_of_each", lands: []string{"Island", "Plains", "Swamp"}},
		{name: "one_symbol_unpaid", lands: []string{"Island", "Island", "Swamp"}, want: engine.ErrNotEnoughMana},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var battlefield []engine.Permanent
			for _, land := range tc.lands {
				battlefield = append(battlefield, engine.Permanent{Card: land})
			}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Lurrus of the Dream-Den"}}, {Life: 20}},
				Battlefield: battlefield,
			})

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Lurrus of the Dream-Den) with %v error = %v, want %v", tc.lands, err, tc.want)
			}
		})
	}
}
