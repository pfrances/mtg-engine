package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestLilianasReaverHasTheDamagedPlayerDiscardAndCreatesATappedZombie checks "Whenever this creature deals combat damage to a player, that player discards a
// card and you create a tapped 2/2 black Zombie creature token.".
func TestLilianasReaverHasTheDamagedPlayerDiscardAndCreatesATappedZombie(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Liliana's Reaver")...)
	s.Players[1].Hand = []string{"Island"}
	g := mustGameAt(t, s)

	mustAttackPlayerOne(t, g, mustPermanentNamed(t, g, 0, "Liliana's Reaver").ID)
	mustPassTo(t, g, 3, model.StepEndOfCombat)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Graveyard(1) = %q, want Island", got)
	}
	if got, want := tappedOf(t, g, "Zombie Token"), []bool{true}; !slices.Equal(got, want) {
		t.Errorf("the Zombie tokens are tapped: %v, want %v", got, want)
	}
}

// TestLilianasReaverHasNoOtherOpponentDiscard checks "that player", of two opponents.
func TestLilianasReaverHasNoOtherOpponentDiscard(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Liliana's Reaver")...)
	s.Players[1].Hand = []string{"Island"}
	s.Players[2].Hand = []string{"Forest"}
	g := mustGameAt(t, s)

	mustAttackPlayerOne(t, g, mustPermanentNamed(t, g, 0, "Liliana's Reaver").ID)
	mustPassTo(t, g, 3, model.StepEndOfCombat)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Graveyard(1) = %q, want Island", got)
	}
	if got := names(g, g.Hand(2)); !slices.Equal(got, []string{"Forest"}) {
		t.Errorf("Hand(2) = %q, want Forest", got)
	}
}
