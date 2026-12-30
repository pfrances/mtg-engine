package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLingeringSoulsCreatesTwoFlyingSpiritsAndAgainWithFlashback checks "Create two 1/1 white Spirit creature tokens with flying." and "Flashback {1}{B}" (702.34a).
func TestLingeringSoulsCreatesTwoFlyingSpiritsAndAgainWithFlashback(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lingering Souls"}, permanentsNamed("Plains", "Plains", "Plains", "Swamp", "Swamp")...))

	mustCastAndResolve(t, g, "Lingering Souls")

	spirit := mustPermanentNamed(t, g, 0, "Spirit Token")
	if spirit.Power != 1 || spirit.Toughness != 1 || spirit.Colors != model.NewColors(model.ColorWhite) || !spirit.Keywords.Has(model.KeywordFlying) {
		t.Errorf("the token is %d/%d of colors %v and keywords %v, want a 1/1 white one with flying", spirit.Power, spirit.Toughness, spirit.Colors, spirit.Keywords)
	}
	if got := countNamed(g, 0, "Spirit Token"); got != 2 {
		t.Errorf("player 0 has %d Spirit tokens, want 2", got)
	}

	mustCastWithFlashback(t, g, "Lingering Souls", engine.CastChoices{})

	if got := countNamed(g, 0, "Spirit Token"); got != 4 {
		t.Errorf("player 0 has %d Spirit tokens after its flashback, want 4", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Lingering Souls"}) {
		t.Errorf("Exile() = %q, want Lingering Souls", got)
	}
}
