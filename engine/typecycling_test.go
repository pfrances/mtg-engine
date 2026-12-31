package engine_test

// Horta: "Trample / Basic landcycling {2}".

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const horta = "Horta"

// TestRule702_29e_TypecyclingSearchesForACardOfItsType checks 702.29e, 701.23a: basic landcycling discards Horta as a cost, and finds the basic land card of the
// library, not the card that isn't one, and only one of the two there.
func TestRule702_29e_TypecyclingSearchesForACardOfItsType(t *testing.T) {
	t.Parallel()

	s := cyclingStart(horta)
	s.Players[0].Library = engine.NewLibrary("Grizzly Bears", "Island", "Forest")
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.ActivateAbility(0, inHand(t, g, 0, horta), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(basic landcycling) returned unexpected error: %v", err)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{horta}) {
		t.Errorf("graveyard with the ability on the stack = %v, want Horta", got)
	}
	resolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("hand = %v, want the Island", got)
	}
	got := names(g, g.Library(0))
	slices.Sort(got)
	if !slices.Equal(got, []string{"Forest", "Grizzly Bears"}) {
		t.Errorf("library = %v, want the two cards not found", got)
	}
}

// TestRule702_29e_TypecyclingShufflesAfterASearchThatFindsNothing checks 702.29e, 701.24a: with no basic land card in the library, it is shuffled all the same.
func TestRule702_29e_TypecyclingShufflesAfterASearchThatFindsNothing(t *testing.T) {
	t.Parallel()

	library := []string{"Grizzly Bears", "Hill Giant", "Lightning Greaves", "Dissenter's Deliverance", "Macetail Hystrodon", "Reconstructed Thopter", "Relentless Drednok", "Horta"}
	s := cyclingStart(horta)
	s.Players[0].Library = engine.NewLibrary(library...)
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.ActivateAbility(0, inHand(t, g, 0, horta), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(basic landcycling) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := names(g, g.Library(0)); slices.Equal(got, library) || len(got) != len(library) {
		t.Errorf("library = %v, want the %d cards shuffled", got, len(library))
	}
}

// TestRule702_29f_ACardWithTypecyclingHasCycling checks 702.29f, 702.29b: Horta has cycling, on the battlefield too, which is what an effect that looks
// for a card with cycling reads.
func TestRule702_29f_ACardWithTypecyclingHasCycling(t *testing.T) {
	t.Parallel()

	s := cyclingStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: horta})
	g := mustStartAt(t, engine.Config{}, s)

	if o, _ := g.Object(g.Permanents(0)[len(g.Permanents(0))-1]); !o.Keywords.Has(model.KeywordCycling) {
		t.Errorf("Horta has keywords %v, want cycling", o.Keywords)
	}
}
