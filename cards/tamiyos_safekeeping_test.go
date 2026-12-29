package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestTamiyosSafekeepingProtectsYourPermanentAndGains2Life checks "Target permanent you control gains hexproof and indestructible until end of turn. You gain 2 life.".
func TestTamiyosSafekeepingProtectsYourPermanentAndGains2Life(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Tamiyo's Safekeeping"}, with(forests(1), "Grizzly Bears")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if !bears.Keywords.Has(model.KeywordHexproof) || !bears.Keywords.Has(model.KeywordIndestructible) {
		t.Error("Grizzly Bears has no hexproof and indestructible")
	}
	if got := mustPlayer(t, g, 0).Life; got != 22 {
		t.Errorf("Player(0).Life = %d, want 22", got)
	}
}

// TestTamiyosSafekeepingTargetsOnlyYourPermanents checks "permanent you control".
func TestTamiyosSafekeepingTargetsOnlyYourPermanents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Tamiyo's Safekeeping"}, with(opponents("Sol Ring"), "Forest")...))

	if got := targetNames(g, g.Hand(0)[0]); slices.Contains(got, "Sol Ring") {
		t.Errorf("targets = %q, want no permanent of an opponent's", got)
	}
}
