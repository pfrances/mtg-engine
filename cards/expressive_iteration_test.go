package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestExpressiveIterationTakesOneBottomsOneAndExilesOneToPlayThisTurn checks "Look at the top three cards of your library. Put one of them into your hand, put
// one of them on the bottom of your library, and exile one of them. You may play the exiled card this turn.".
func TestExpressiveIterationTakesOneBottomsOneAndExilesOneToPlayThisTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Expressive Iteration"}, permanentsNamed("Island", "Mountain")...)
	s.Players[0].Library = engine.NewLibrary("Hill Giant", "Forest", "Grizzly Bears", "Opt")
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	// The default chooser takes the first of what is offered, top first.
	if got, want := names(g, g.Hand(0)), []string{"Opt"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Library(0)), []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
	wantExiled(t, g, "Forest")
	if _, err := g.PlayLand(0, g.Exile()[0]); err != nil {
		t.Errorf("PlayLand(0, the exiled card) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, 4, model.StepPrecombatMain)
}

// TestExpressiveIterationsCardStaysExiledAfterTheTurn checks "this turn".
func TestExpressiveIterationsCardStaysExiledAfterTheTurn(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Expressive Iteration"}, permanentsNamed("Island", "Mountain")...)
	s.Players[0].Library = engine.NewLibrary("Hill Giant", "Forest", "Grizzly Bears", "Opt")
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if _, err := g.PlayLand(0, g.Exile()[0]); err == nil {
		t.Error("PlayLand(0, the exiled card) on a later turn returned no error, want it refused")
	}
}
