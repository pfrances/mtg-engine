package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestMemnarchCreatesTwoMyrAsItEnters checks "When Memnarch enters, create two 1/1 colorless Myr artifact creature tokens.".
func TestMemnarchCreatesTwoMyrAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Memnarch, the Warden"}, swamps(10)...))

	mustCastAndResolve(t, g, "Memnarch, the Warden")

	myr := mustPermanentNamed(t, g, 0, "Myr Token")
	artifactCreature := model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)
	if myr.Power != 1 || myr.Toughness != 1 || myr.Colors != 0 || myr.Types != artifactCreature {
		t.Errorf("the token is %d/%d of colors %v and types %v, want a 1/1 colorless artifact creature", myr.Power, myr.Toughness, myr.Colors, myr.Types)
	}
	if got := countNamed(g, 0, "Myr Token"); got != 2 {
		t.Errorf("player 0 has %d Myr tokens, want 2", got)
	}
}

// TestMemnarchDrawsForEachArtifactYouControlAsItAttacks checks "Whenever Memnarch attacks, draw a card for each artifact you control.": itself included,
// an opponent's and your lands not.
func TestMemnarchDrawsForEachArtifactYouControlAsItAttacks(t *testing.T) {
	t.Parallel()

	battlefield := append(permanentsNamed("Memnarch, the Warden", "Sol Ring", "Mind Stone", "Forest"), opponents("Sol Ring")...)
	g := mustGameAt(t, mainPhase(nil, battlefield...))

	mustAttackWithFirstAndResolve(t, g)

	if got := handSize(g); got != 3 {
		t.Errorf("player 0 holds %d cards, want 3", got)
	}
}

// TestMemnarchIsIndestructible checks "Indestructible".
func TestMemnarchIsIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Day of Judgment"}, append(lands("Plains", 4), permanentsNamed("Memnarch, the Warden", "Grizzly Bears")...)...))

	mustCastAndResolve(t, g, "Day of Judgment")

	if memnarch, bears := countNamed(g, 0, "Memnarch, the Warden"), countNamed(g, 0, "Grizzly Bears"); memnarch != 1 || bears != 0 {
		t.Errorf("after Day of Judgment, player 0 controls %q, want Memnarch and no Grizzly Bears", names(g, g.Permanents(0)))
	}
}
