package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestAetherizeReturnsTheAttackingCreatures checks "Return all attacking creatures to their owner's hand.": one that isn't attacking stays.
func TestAetherizeReturnsTheAttackingCreatures(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Aetherize"}, append(lands("Island", 4), theirs("Grizzly Bears", "Hill Giant")...)...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, s.Turn, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1) // player 1

	mustCastAndResolve(t, g, "Aetherize")

	if got := names(g, g.Hand(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Hand(1) = %q, want Grizzly Bears", got)
	}
	if got := countNamed(g, 1, "Hill Giant"); got != 1 {
		t.Errorf("player 1 controls %d Hill Giants, want the one that didn't attack", got)
	}
}
