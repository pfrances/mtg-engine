package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestSoulGuideLanternExilesACardFromAGraveyardAsItEnters checks "When this artifact enters, exile target card from a graveyard.".
func TestSoulGuideLanternExilesACardFromAGraveyardAsItEnters(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Soul-Guide Lantern"}, permanentsNamed("Forest")...)
	s.Players[1].Graveyard = []string{"Grizzly Bears"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Soul-Guide Lantern")

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("exile = %q, want Grizzly Bears", got)
	}
}

// TestSoulGuideLanternExilesTheGraveyardsOfItsControllersOpponents checks "{T}, Sacrifice this artifact: Exile each opponent's graveyard.".
func TestSoulGuideLanternExilesTheGraveyardsOfItsControllersOpponents(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Soul-Guide Lantern")...)
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Graveyard: []string{"Hill Giant"}})
	s.Players[0].Graveyard = []string{"Sol Ring"}
	s.Players[1].Graveyard = []string{"Grizzly Bears", "Opt"}
	g := mustGameAt(t, s)

	mustActivateAndResolve(t, g, "Soul-Guide Lantern", 1)

	if got := len(g.Graveyard(1)) + len(g.Graveyard(2)); got != 0 {
		t.Errorf("the opponents' graveyards hold %d cards, want 0", got)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Sol Ring", "Soul-Guide Lantern"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestSoulGuideLanternDrawsACard checks "{1}, {T}, Sacrifice this artifact: Draw a card.".
func TestSoulGuideLanternDrawsACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Soul-Guide Lantern", "Forest")...))

	mustActivateAndResolve(t, g, "Soul-Guide Lantern", 2)

	if got := handSize(g); got != 1 {
		t.Errorf("hand = %d cards, want 1", got)
	}
}

// TestSoulGuideLanternDrawsNothingWithoutMana checks "{1}".
func TestSoulGuideLanternDrawsNothingWithoutMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Soul-Guide Lantern")...))

	assertCantActivate(t, g, "Soul-Guide Lantern", 2, engine.CastChoices{})
}
