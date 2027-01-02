package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVisceraSeerSacrificesACreatureToScry checks "Sacrifice a creature: Scry 1.".
func TestVisceraSeerSacrificesACreatureToScry(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, bottomer{}, mainPhase(nil, permanentsNamed("Viscera Seer", "Grizzly Bears")...))
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustActivate(t, g, "Viscera Seer", 0, engine.CastChoices{Paid: []model.ObjectID{bears}})
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got := names(g, g.Library(0)); got[0] != "Island" {
		t.Errorf("Library(0) = %q, want Island, its top card, on the bottom", got)
	}
}
