package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_23g_SilverSurferOffersASearchForGalactusThatFindsNothingAndShuffles checks 701.23g, 701.24a: when Silver Surfer, Galactus's Herald enters, its controller may search their library
// for a card named Galactus, Devourer of Worlds, a card the catalog doesn't hold, so none is found, and the library is shuffled all the same.
func TestRule701_23g_SilverSurferOffersASearchForGalactusThatFindsNothingAndShuffles(t *testing.T) {
	t.Parallel()

	const surfer = "Silver Surfer, Galactus's Herald"
	offered := false
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionSearch && len(c.Options) == 1 && c.Options[0].Kind == choices.OptionKindDo {
			offered = true
			return []int{0}
		}
		return nil
	}}
	cfg, decks := pairConfig(model.FormatCommander, surfer)
	cfg.Chooser = chooser
	decks[pairedPlayer].Library = distinctCards()
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	handBefore := names(g, g.Hand(pairedPlayer))
	libraryBefore := g.Library(pairedPlayer)

	mustCastFromCommandZone(t, g, surfer, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // the triggered ability resolves

	if !offered {
		t.Error("the controller of Silver Surfer wasn't offered a search of their library")
	}
	if hand := names(g, g.Hand(pairedPlayer)); !slices.Equal(hand, handBefore) {
		t.Errorf("Hand(%d) after Silver Surfer entered = %q, want %q: there is no Galactus to find", pairedPlayer, hand, handBefore)
	}
	if library := g.Library(pairedPlayer); slices.Equal(library, libraryBefore) {
		t.Errorf("Library(%d) after Silver Surfer entered = %v, want it shuffled from %v", pairedPlayer, library, libraryBefore)
	}
}
