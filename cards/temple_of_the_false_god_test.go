package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTempleOfTheFalseGodAddsTwoColorlessManaFromFiveLandsOn checks "{T}: Add {C}{C}. Activate only if you control five or more lands.": the Temple and two
// untapped Plains pay {4} beside two tapped Plains, five lands, and not beside one, four lands, the opponent's Plains counting for nothing.
func TestTempleOfTheFalseGodAddsTwoColorlessManaFromFiveLandsOn(t *testing.T) {
	t.Parallel()

	for _, tapped := range []int{1, 2} {
		s := engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Hedron Archive"}}, {Life: 20}},
			Battlefield: permanentsNamed("Temple of the False God", "Plains", "Plains"),
		}
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1})
		for range tapped {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains", Tapped: true})
		}
		g := mustGameAt(t, s)

		err := g.CastSpell(0, mustInHand(t, g, "Hedron Archive"), engine.CastChoices{})

		if five := tapped == 2; (err == nil) != five {
			t.Errorf("with %d lands, CastSpell(0, Hedron Archive) returned error %v, want cast %t", 3+tapped, err, five)
		}
	}
}
