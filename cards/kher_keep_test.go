package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKherKeepCreatesAKoboldForOneAndRed checks "{1}{R}, {T}: Create a 0/1 red Kobold creature token named Kobolds of Kher Keep.", and "{T}: Add {C}.".
func TestKherKeepCreatesAKoboldForOneAndRed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Kher Keep", "Mountain", "Forest")...))

	mustActivateAndResolve(t, g, "Kher Keep", 1)

	kobold := mustPermanentNamed(t, g, 0, "Kobolds of Kher Keep")
	if !kobold.Token || kobold.Power != 0 || kobold.Toughness != 1 || kobold.Colors != model.NewColors(model.ColorRed) || !kobold.Subtypes.Has("Kobold") {
		t.Errorf("the token is %d/%d, a token %t, of colors %v and subtypes %v, want a 0/1 red Kobold token",
			kobold.Power, kobold.Toughness, kobold.Token, kobold.Colors, kobold.Subtypes)
	}
	if !mustPermanentNamed(t, g, 0, "Kher Keep").Tapped {
		t.Errorf("Kher Keep is untapped after its ability, want tapped")
	}
}

// TestKherKeepNeedsRedForItsKobold checks the {R} of "{1}{R}, {T}", and that "{T}: Add {C}." adds colorless mana.
func TestKherKeepNeedsRedForItsKobold(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Kher Keep", "Forest", "Forest")...))

	assertCantActivate(t, g, "Kher Keep", 1, engine.CastChoices{})
	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Kher Keep").ID, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Kher Keep) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorColorless]; got != 1 {
		t.Errorf("Player(0).ManaPool[colorless] = %d, want 1", got)
	}
}
