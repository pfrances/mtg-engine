package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestPestControlDestroysNonlandPermanentsWithManaValueOneOrLess checks "Destroy all nonland permanents with mana value 1 or less." on each player's side:
// a land stays, and so does a permanent of mana value 2.
func TestPestControlDestroysNonlandPermanentsWithManaValueOneOrLess(t *testing.T) {
	t.Parallel()

	s := spellStart("Pest Control", []string{"Plains", "Swamp"}, engine.Permanent{Card: "Mother of Runes"})
	s.Battlefield = append(s.Battlefield, opponents("Island", "Grizzly Bears", "Mother of Runes")...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"Plains", "Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Permanents(1)), []string{"Island", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
}

// TestPestControlCycles checks "Cycling {2}" (702.29a).
func TestPestControlCycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Pest Control", []string{"Plains", "Swamp"}))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Pest Control, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
