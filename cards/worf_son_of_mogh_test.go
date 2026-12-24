package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWorfCreatesAnOfficerThatItPumps checks "Menace. Other Officers you control get +1/+1. Whenever you draw your second card each turn, create a 1/1 red
// Officer creature token.".
func TestWorfCreatesAnOfficerThatItPumps(t *testing.T) {
	t.Parallel()

	s := carefulStudyStart("Worf, Son of Mogh")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Ro Laren, Double Agent", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	token := mustPermanentNamed(t, g, 0, "Officer Token")
	if token.Power != 2 || token.Toughness != 2 || !token.Colors.Has(model.ColorRed) || !token.Subtypes.Has("Officer") {
		t.Errorf("Officer token = %+v, want a 2/2 red Officer", token)
	}
	worf := mustPermanentNamed(t, g, 0, "Worf, Son of Mogh")
	if worf.Power != 3 || worf.Toughness != 3 || !worf.Keywords.Has(model.KeywordMenace) {
		t.Errorf("Worf = %d/%d with keywords %v, want a 3/3 with menace", worf.Power, worf.Toughness, worf.Keywords)
	}
	theirs := mustPermanentNamed(t, g, 1, "Ro Laren, Double Agent")
	if theirs.Power != 3 {
		t.Errorf("an opponent's Officer has power %d, want 3", theirs.Power)
	}
}
