package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const quicksilver = "Quicksilver, Speedster"

// TestQuicksilverGivesFlashOnlyWhileTapped checks "As long as Quicksilver is tapped, you may cast spells as though they had flash.".
func TestQuicksilverGivesFlashOnlyWhileTapped(t *testing.T) {
	t.Parallel()

	for _, tapped := range []bool{true, false} {
		t.Run(map[bool]string{true: "tapped", false: "untapped"}[tapped], func(t *testing.T) {
			t.Parallel()

			s := opponentsTurn("Opt", []string{"Island"}, quicksilver, "Forest", "Forest", "Island")
			s.Players[0].Hand = []string{"Grizzly Bears"}
			s.Battlefield[0].Tapped = tapped
			s.Battlefield[3].Tapped = true // a tapped permanent of yours that isn't Quicksilver
			g := mustGameAt(t, s)
			mustPass(t, g, 1)

			err := g.CastSpell(0, mustInHand(t, g, "Grizzly Bears"), engine.CastChoices{})

			if (err == nil) != tapped {
				t.Errorf("CastSpell(Grizzly Bears) error = %v, want it allowed: %t", err, tapped)
			}
		})
	}
}

// TestQuicksilverHasFlashDoubleStrikeAndHaste checks "Flash" and "Double strike, haste".
func TestQuicksilverHasFlashDoubleStrikeAndHaste(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Opt", []string{"Island"}, "Mountain", "Mountain", "Island", "Island", "Island")
	s.Players[0].Hand = []string{quicksilver}
	g := mustGameAt(t, s)
	mustPass(t, g, 1)

	mustCastAndResolve(t, g, quicksilver)

	keywords := mustPermanentNamed(t, g, 0, quicksilver).Keywords
	if !keywords.Has(model.KeywordDoubleStrike) || !keywords.Has(model.KeywordHaste) {
		t.Errorf("Keywords = %v, want double strike and haste", keywords)
	}
}
