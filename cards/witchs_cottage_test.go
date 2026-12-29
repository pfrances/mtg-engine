package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWitchsCottageAddsBlack checks "({T}: Add {B}.)", its Swamp type's.
func TestWitchsCottageAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Witch's Cottage")
}

// TestWitchsCottageEnteringUntappedPutsACreatureCardOnTopOfYourLibrary checks "When this land enters untapped, you may put target creature card from your
// graveyard on top of your library.": nothing as it enters tapped.
func TestWitchsCottageEnteringUntappedPutsACreatureCardOnTopOfYourLibrary(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		swamps    int
		card      string
		chooser   engine.Chooser
		graveyard []string // after the land, the card being otherwise on top of the library
	}{
		{"untapped", 3, "Hill Giant", nil, nil},
		{"tapped", 2, "Hill Giant", nil, []string{"Hill Giant"}},
		{"declined", 3, "Hill Giant", decliner{declined: []model.Action{model.ActionPutOnTop}}, []string{"Hill Giant"}},
		{"no creature card", 3, "Opt", nil, []string{"Opt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Witch's Cottage"}, swamps(tc.swamps)...)
			s.Players[0].Graveyard = []string{tc.card}
			g := mustGameChoosingAt(t, tc.chooser, s)

			if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
				t.Fatalf("PlayLand(0, Witch's Cottage) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Graveyard(0)); !slices.Equal(got, tc.graveyard) {
				t.Errorf("Graveyard(0) = %q, want %q", got, tc.graveyard)
			}
			if library := names(g, g.Library(0)); (library[len(library)-1] == tc.card) != (tc.graveyard == nil) {
				t.Errorf("Library(0) = %q, want the %s on top: %v", library, tc.card, tc.graveyard == nil)
			}
		})
	}
}

// TestWitchsCottageSeesNoOtherPermanentEnter checks "this land".
func TestWitchsCottageSeesNoOtherPermanentEnter(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Severed Legion"}, with(swamps(3), "Witch's Cottage")...)
	s.Players[0].Graveyard = []string{"Hill Giant"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Severed Legion")

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Graveyard(0) = %q, want Hill Giant kept", got)
	}
}
