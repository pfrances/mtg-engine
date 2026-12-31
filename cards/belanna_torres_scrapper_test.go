package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBElannaTorresDrawsForAnArtifactRevealedOrGetsTwoCounters checks "{2}, {T}: Surveil 2, then you may reveal the top card of your library. If an artifact card is revealed this way, draw a card. If you don't draw a card this way, put two +1/+1 counters on B'Elanna Torres.".
func TestBElannaTorresDrawsForAnArtifactRevealedOrGetsTwoCounters(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		library         []string
		drawn, counters int
	}{
		{[]string{"Sol Ring"}, 1, 0},
		{[]string{"Island"}, 0, 2},
		{nil, 0, 2},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(c.library...)}, {Life: 20}},
			Battlefield: permanentsNamed("B'Elanna Torres, Scrapper", "Island", "Island"),
		})
		belanna := mustPermanentNamed(t, g, 0, "B'Elanna Torres, Scrapper").ID

		if err := g.ActivateAbility(0, belanna, 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, B'Elanna Torres) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != c.drawn {
			t.Errorf("with %q in the library, len(Hand(0)) = %d, want %d", c.library, got, c.drawn)
		}
		if got := mustPermanentNamed(t, g, 0, "B'Elanna Torres, Scrapper").Counters.Of(model.CounterKindPlusOnePlusOne); got != c.counters {
			t.Errorf("with %q in the library, +1/+1 counters = %d, want %d", c.library, got, c.counters)
		}
	}
}

// TestBElannaTorresDidNotDrawTheCommanderPutInTheCommandZoneInstead checks 121.1, 903.9b: an artifact commander revealed, then put into the command zone as it would be drawn,
// isn't a card drawn this way, so B'Elanna gets the counters.
func TestBElannaTorresDidNotDrawTheCommanderPutInTheCommandZoneInstead(t *testing.T) {
	t.Parallel()

	commander := []engine.Commander{{Card: "Data, Exploring Humanity"}}
	g := mustGameOfFormatAt(t, model.FormatCommander, engine.DefaultChooser{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Library: engine.NewLibrary("Data, Exploring Humanity"), Commanders: commander},
			{Life: 40, Library: engine.NewLibrary("Data, Exploring Humanity"), Commanders: commander},
		},
		Battlefield: permanentsNamed("B'Elanna Torres, Scrapper", "Island", "Island"),
	})
	belanna := mustPermanentNamed(t, g, 0, "B'Elanna Torres, Scrapper").ID

	if err := g.ActivateAbility(0, belanna, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, B'Elanna Torres) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	counters := mustPermanentNamed(t, g, 0, "B'Elanna Torres, Scrapper").Counters.Of(model.CounterKindPlusOnePlusOne)
	if hand := len(g.Hand(0)); hand != 0 || counters != 2 {
		t.Errorf("hand, +1/+1 counters = %d, %d, want 0, 2", hand, counters)
	}
}
