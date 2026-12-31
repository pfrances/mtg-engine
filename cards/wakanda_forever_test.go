package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWakandaForeverPutsOnePermanentOntoTheBattlefieldAndOneIntoYourHand checks "Reveal the top six cards of your library. You may put a permanent card from
// among them onto the battlefield with an indestructible counter on it. You may put a permanent card from among them into your hand. Put the rest into your
// graveyard.".
func TestWakandaForeverPutsOnePermanentOntoTheBattlefieldAndOneIntoYourHand(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		chooser        engine.Chooser
		battlefield    int // permanents of the revealed cards
		hand           []string
		inTheGraveyard int // with Wakanda Forever!
	}{
		{nil, 1, []string{"Sol Ring"}, 5},
		{decliner{declined: []model.Action{model.ActionPutOntoBattlefield}}, 0, []string{"Grizzly Bears"}, 6},
		{decliner{declined: []model.Action{model.ActionPutIntoHand}}, 1, nil, 6},
	} {
		s := mainPhase([]string{"Wakanda Forever!"}, forests(6)...)
		s.Players[0].Library = engine.NewLibrary("Hill Giant", "Opt", "Opt", "Opt", "Sol Ring", "Opt", "Grizzly Bears")
		g := mustGameChoosingAt(t, c.chooser, s)

		mustCastFromHandAndResolve(t, g)

		if got := len(g.Permanents(0)) - 6; got != c.battlefield {
			t.Errorf("permanents put onto the battlefield = %d, want %d", got, c.battlefield)
		}
		if got := names(g, g.Hand(0)); !slices.Equal(got, c.hand) {
			t.Errorf("Hand(0) = %q, want %q", got, c.hand)
		}
		if got := len(g.Graveyard(0)); got != c.inTheGraveyard {
			t.Errorf("Graveyard(0) = %q, want %d cards", names(g, g.Graveyard(0)), c.inTheGraveyard)
		}
		if c.battlefield == 1 && mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindIndestructible) != 1 {
			t.Error("Grizzly Bears has no indestructible counter")
		}
		if got := len(g.Library(0)); got != 1 {
			t.Errorf("cards left in the library = %d, want the seventh", got)
		}
	}
}
