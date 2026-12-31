package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBalanceOfTerrorDestroysAnOpponentsArtifactThenExilesTheControllersCreatureUntilTheNextEndStep checks "I — Destroy up to one other target artifact
// or enchantment. II, III — Exile up to one other target permanent you control. Return that card to the battlefield under its owner's control at the
// beginning of the next end step.", over three of its controller's turns: neither Balance of Terror nor, for the exile, the opponent's
// creature can be targeted.
func TestBalanceOfTerrorDestroysAnOpponentsArtifactThenExilesTheControllersCreatureUntilTheNextEndStep(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island", "Island", "Island"}
	g := mustGameChoosingAt(t, targeting{"Balance of Terror", "Windborn Muse", "Talisman of Dominance", "Grizzly Bears"}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Balance of Terror"}, Library: engine.NewLibrary(islands...)}, {Life: 20, Library: engine.NewLibrary(islands...)}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant", Owner: 1},
			{Card: "Talisman of Dominance", Owner: 1, EnteredUnder: 1}, {Card: "Windborn Muse", Owner: 1, EnteredUnder: 1},
		},
	})
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	if got, want := names(g, g.Graveyard(1)), []string{"Talisman of Dominance"}; !slices.Equal(got, want) {
		t.Fatalf("Graveyard(1) = %q after chapter I, want %q", got, want)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustResolveStack(t, g)
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q after chapter II, want %q", got, want)
	}
	mustPassTo(t, g, 5, model.StepEnd)
	mustResolveStack(t, g)
	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID; got == bears {
		t.Errorf("Grizzly Bears is object %d at the end step, want a new object", got)
	}

	mustPassTo(t, g, 7, model.StepPrecombatMain)
	mustResolveStack(t, g)
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q after chapter III, want %q", got, want)
	}
	mustPassTo(t, g, 7, model.StepEnd)
	mustResolveStack(t, g)
	mustPermanentNamed(t, g, 0, "Grizzly Bears")
}

// TestBalanceOfTerrorReturnsAPermanentItsControllerDoesNotOwnToItsOwner checks "under its owner's control" of chapter II, and "up to one" of chapter I: its controller targets nothing.
func TestBalanceOfTerrorReturnsAPermanentItsControllerDoesNotOwnToItsOwner(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island", "Island", "Island"}
	g := mustGameChoosingAt(t, targeting{"Hill Giant"}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Balance of Terror"}, Library: engine.NewLibrary(islands...)}, {Life: 20, Library: engine.NewLibrary(islands...)}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Hill Giant", Owner: 1}, {Card: "Talisman of Dominance", Owner: 1, EnteredUnder: 1},
		},
	})

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepEnd)
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 1, "Hill Giant")
	mustPermanentNamed(t, g, 1, "Talisman of Dominance")
}
