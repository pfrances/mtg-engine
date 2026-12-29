package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// byFireblastsOwnCost is the way of casting Fireblast from one's hand by sacrificing two Mountains, with player 1 as its target and the Mountains named.
func byFireblastsOwnCost(mountains ...model.ObjectID) engine.CastChoices {
	return engine.CastChoices{
		Way:     spellcast.Way{AlternativeCost: model.AlternativeCostKindRatherThanPayingManaCost},
		Targets: [][]model.Target{{model.TargetPlayer(1)}},
		Paid:    mountains,
	}
}

// TestFireblastIsCastBySacrificingTwoMountains checks "You may sacrifice two Mountains rather than pay this spell's mana cost. Fireblast deals 4 damage to any target.",
// with no mana to pay: a tapped Mountain can be sacrificed.
func TestFireblastIsCastBySacrificingTwoMountains(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Fireblast"}, permanentsNamed("Mountain", "Mountain", "Forest")...)
	s.Battlefield[0].Tapped = true
	g := mustGameAt(t, s)
	fireblast, mountains := mustInHand(t, g, "Fireblast"), g.Permanents(0)[:2]

	if got := g.CastOptions(0, fireblast, byFireblastsOwnCost()).Paid; !slices.Equal(got, mountains) {
		t.Fatalf("CastOptions(Fireblast).Paid = %v, want the two Mountains %v", names(g, got), mountains)
	}
	if err := g.CastSpell(0, fireblast, byFireblastsOwnCost(mountains...)); err != nil {
		t.Fatalf("CastSpell(0, Fireblast) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 16 {
		t.Errorf("Player(1).Life = %d, want 16", got)
	}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Forest"}) {
		t.Errorf("Permanents(0) = %q, want the Forest alone", got)
	}
}

// TestFireblastAsksForTwoMountainsYouControl checks "two Mountains" the caster controls: one Mountain of theirs, one of an opponent's and a Forest don't pay.
func TestFireblastAsksForTwoMountainsYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Fireblast"}, append(permanentsNamed("Mountain", "Forest"), opponents("Mountain")...)...))
	fireblast := mustInHand(t, g, "Fireblast")
	mountain, forest, theirs := g.Permanents(0)[0], g.Permanents(0)[1], g.Permanents(1)[0]

	for _, paid := range [][]model.ObjectID{{mountain}, {mountain, forest}, {mountain, theirs}, {mountain, mountain}} {
		if err := g.CastSpell(0, fireblast, byFireblastsOwnCost(paid...)); !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("CastSpell(0, Fireblast, sacrificing %q) error = %v, want %v", names(g, paid), err, engine.ErrIllegalPaid)
		}
	}
}
