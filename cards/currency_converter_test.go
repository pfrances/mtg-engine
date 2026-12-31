package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCurrencyConverterExilesWhatYouDiscardThenConvertsIt checks "Whenever you discard a card, you may exile that card from your graveyard." and "Put a card exiled
// with this artifact into its owner's graveyard. If it's a land card, create a Treasure token. If it's a nonland card, create a 2/2 black Rogue creature token.".
func TestCurrencyConverterExilesWhatYouDiscardThenConvertsIt(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, card, token string
		chooser           engine.Chooser
		exiled, tokens    int
	}{
		{name: "land", card: "Forest", token: "Treasure Token", exiled: 1, tokens: 1},
		{name: "nonland", card: "Grizzly Bears", token: "Rogue Token", exiled: 1, tokens: 1},
		{name: "not exiled", card: "Grizzly Bears", token: "Rogue Token", chooser: decliner{declined: []model.Action{model.ActionExile}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Careful Study"}, permanentsNamed("Currency Converter", "Island")...)
			s.Players[0].Library = engine.NewLibrary(tt.card, tt.card)
			g := mustGameChoosingAt(t, tt.chooser, s)
			mustCastAndResolve(t, g, "Careful Study")

			mustActivateAndResolve(t, g, "Currency Converter", 2)

			if got := len(g.Exile()); got != tt.exiled {
				t.Errorf("len(Exile()) = %d, want %d of the two discarded", got, tt.exiled)
			}
			if got := countNamed(g, 0, tt.token); got != tt.tokens {
				t.Errorf("player 0 controls %d %s, want %d", got, tt.token, tt.tokens)
			}
			if got, want := len(g.Graveyard(0)), 3-tt.exiled; got != want {
				t.Errorf("len(Graveyard(0)) = %d, want %d", got, want)
			}
		})
	}
}

// TestCurrencyConverterDrawsThenDiscards checks "{2}, {T}: Draw a card, then discard a card.", whose discard the artifact exiles.
func TestCurrencyConverterDrawsThenDiscards(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Forest"}, permanentsNamed("Currency Converter", "Island", "Island")...))
	library := len(g.Library(0))

	mustActivateAndResolve(t, g, "Currency Converter", 1)

	if len(g.Hand(0)) != 1 || len(g.Library(0)) != library-1 || len(g.Exile()) != 1 {
		t.Errorf("len(Hand(0)), len(Library(0)), len(Exile()) = %d, %d, %d, want 1, %d, 1", len(g.Hand(0)), len(g.Library(0)), len(g.Exile()), library-1)
	}
}
