package cards_test

import "testing"

// TestUndeadAugurDrawsAndLosesOneLifeForItselfAndEachZombieYouControlThatDies checks "Whenever this creature or another Zombie you control dies, you draw a
// card and lose 1 life.", a token Zombie included: not for a creature that is no Zombie or a Zombie of an opponent's.
func TestUndeadAugurDrawsAndLosesOneLifeForItselfAndEachZombieYouControlThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, routStart(append(with(theirs("Severed Legion"), "Undead Augur", "Khenra Eternal", "Grizzly Bears"), severedLegionToken())...))

	mustCastAndResolve(t, g, "Rout")

	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("Player(0).Life = %d, want 17", got)
	}
	if got := handSize(g); got != 3 {
		t.Errorf("player 0 has %d cards in hand, want 3", got)
	}
}

// TestUndeadAugurThatIsNoZombieDrawsAsItDies checks "this creature": the Augur assimilated is a Borg and no Zombie.
func TestUndeadAugurThatIsNoZombieDrawsAsItDies(t *testing.T) {
	t.Parallel()

	g := assimilated(t, "Undead Augur")

	mustCastAndResolve(t, g, "Rout")

	if got := mustPlayer(t, g, 0).Life; got != 19 {
		t.Errorf("Player(0).Life = %d, want 19", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1", got)
	}
}
