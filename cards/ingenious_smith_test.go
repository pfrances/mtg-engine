package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestIngeniousSmithTakesAnArtifactAndPutsTheRestOnTheBottom checks "When this creature enters, look at the top four cards of your library. You may reveal an
// artifact card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.": the fifth card is not looked at.
func TestIngeniousSmithTakesAnArtifactAndPutsTheRestOnTheBottom(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Ingenious Smith"}, lands("Plains", 2)...)
	s.Players[0].Library = engine.NewLibrary("Hedron Archive", "Island", "Forest", "Mind Stone", "Plains", "Swamp") // the top one last
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Ingenious Smith")

	if got, want := names(g, g.Hand(0)), []string{"Mind Stone"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	got := names(g, g.Library(0))
	if len(got) != 5 || !slices.Equal(got[3:], []string{"Hedron Archive", "Island"}) {
		t.Errorf("Library(0) = %q, want the two cards not looked at on top", got)
	}
}

// TestIngeniousSmithPutsTheCardsOnTheBottomInARandomOrder checks "in a random order": with no artifact, the cards go back in an order the game's random source
// gives, which is not the one they were in, for this seed.
func TestIngeniousSmithPutsTheCardsOnTheBottomInARandomOrder(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Ingenious Smith"}, lands("Plains", 2)...)
	s.Players[0].Library = engine.NewLibrary("Desert", "Island", "Forest", "Plains", "Swamp")
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Ingenious Smith")

	got := names(g, g.Library(0))
	if len(got) != 5 || got[4] != "Desert" || slices.Equal(got[:4], []string{"Island", "Forest", "Plains", "Swamp"}) {
		t.Errorf("Library(0) = %q, want Desert on top of the four others in another order", got)
	}
}

// TestIngeniousSmithCountsArtifactsOnceEachTurn checks "Whenever one or more artifacts you control enter, put a +1/+1 counter on this creature. This ability
// triggers only once each turn.".
func TestIngeniousSmithCountsArtifactsOnceEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mind Stone", "Mind Stone"}, with(lands("Plains", 4), "Ingenious Smith")...))

	for range 2 {
		mustCastAndResolve(t, g, "Mind Stone")
	}

	if got := mustPermanentNamed(t, g, 0, "Ingenious Smith").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Ingenious Smith has %d counters, want 1", got)
	}
}

// TestIngeniousSmithSeesNoArtifactOfAnOpponents checks "you control".
func TestIngeniousSmithSeesNoArtifactOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Mind Stone", []string{"Plains", "Plains"}, "Ingenious Smith"))

	mustOpponentCastAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Ingenious Smith").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Ingenious Smith has %d counters, want 0", got)
	}
}

// TestIngeniousSmithCountsOnlyArtifacts checks "artifacts": a creature that enters is none.
func TestIngeniousSmithCountsOnlyArtifacts(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(lands("Forest", 2), "Ingenious Smith")...))

	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := mustPermanentNamed(t, g, 0, "Ingenious Smith").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Ingenious Smith has %d counters, want 0", got)
	}
}
