package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// wantBearsTapped checks whether player p's Grizzly Bears is tapped.
func wantBearsTapped(t *testing.T, g *engine.Game, p model.PlayerID, want bool) {
	t.Helper()

	if o := mustPermanentNamed(t, g, p, "Grizzly Bears"); o.Tapped != want {
		t.Errorf("Grizzly Bears of player %d is tapped: %t, want %t", p, o.Tapped, want)
	}
}

// TestFallFromFavorKeepsACreatureTappedUnlessItsControllerIsTheMonarch casts it on an opponent's creature.
func TestFallFromFavorKeepsACreatureTappedUnlessItsControllerIsTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Fall from Favor"}, append(permanentsNamed("Island", "Island", "Island"), theirs("Grizzly Bears")...)...))
	mustCast(t, g, "Fall from Favor", model.Target{Object: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID})
	mustResolveStack(t, g)
	wantMonarch(t, g, 0)
	wantBearsTapped(t, g, 1, true)

	mustPassTo(t, g, 4, model.StepUpkeep)
	wantBearsTapped(t, g, 1, true)
}

// TestFallFromFavorLetsTheMonarchsCreatureUntap casts it on its own caster's creature.
func TestFallFromFavorLetsTheMonarchsCreatureUntap(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Fall from Favor"}, permanentsNamed("Island", "Island", "Island", "Grizzly Bears")...))
	mustCast(t, g, "Fall from Favor", model.Target{Object: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID})
	mustResolveStack(t, g)
	wantBearsTapped(t, g, 0, true)

	mustPassTo(t, g, 5, model.StepUpkeep)
	wantBearsTapped(t, g, 0, false)
}

// TestFallFromFavorDoesNothingToTheUntapStepWhileThereIsNoMonarch checks 726.5.
func TestFallFromFavorDoesNothingToTheUntapStepWhileThereIsNoMonarch(t *testing.T) {
	t.Parallel()

	battlefield := theirs("Grizzly Bears", "Fall from Favor")
	battlefield[0].Tapped, battlefield[1].AttachedTo = true, 1
	g := mustGameAt(t, monarchStart(nil, battlefield...))

	mustPassTo(t, g, 4, model.StepUpkeep)
	wantNoMonarch(t, g)
	wantBearsTapped(t, g, 1, false)
}
