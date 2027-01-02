package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCourtOfGraceCreatesAnAngelInsteadOfASpiritWhileYoureTheMonarch checks both its abilities: entering crowns you, and your upkeep then creates the Angel alone.
func TestCourtOfGraceCreatesAnAngelInsteadOfASpiritWhileYoureTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Court of Grace"}, permanentsNamed("Plains", "Plains", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "Court of Grace")
	wantMonarch(t, g, 0)
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if angels, spirits := permanentsCount(g, "Angel Token"), permanentsCount(g, "Spirit Token"); angels != 1 || spirits != 0 {
		t.Errorf("there are %d Angels and %d Spirits, want 1 and 0", angels, spirits)
	}
}

// TestCourtOfGraceCreatesASpiritWhileAnotherPlayerIsTheMonarch checks the upkeep ability with an opponent the monarch.
func TestCourtOfGraceCreatesASpiritWhileAnotherPlayerIsTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, append(permanentsNamed("Court of Grace"), theirs("Throne of the High City", "Forest", "Forest", "Forest", "Forest")...)...))
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, mustPermanentNamed(t, g, 1, "Throne of the High City").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	wantMonarch(t, g, 1)
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	if angels, spirits := permanentsCount(g, "Angel Token"), permanentsCount(g, "Spirit Token"); angels != 0 || spirits != 1 {
		t.Errorf("there are %d Angels and %d Spirits, want 0 and 1", angels, spirits)
	}
}
