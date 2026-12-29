package cards_test

import "testing"

// TestHeadlessRiderCreatesAZombieForItselfAndEachNontokenZombieYouControlThatDies checks "Whenever this creature or another nontoken Zombie you control dies,
// create a 2/2 black Zombie creature token.": not a token Zombie, a creature that is no Zombie or a Zombie of an opponent's.
func TestHeadlessRiderCreatesAZombieForItselfAndEachNontokenZombieYouControlThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, routStart(append(with(theirs("Severed Legion"), "Headless Rider", "Khenra Eternal", "Grizzly Bears"), severedLegionToken())...))

	mustCastAndResolve(t, g, "Rout")

	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Errorf("player 0 has %d Zombie tokens, want 2", got)
	}
}

// TestHeadlessRiderThatIsNoZombieCreatesAZombieAsItDies checks "this creature": the Rider assimilated is a Borg and no Zombie.
func TestHeadlessRiderThatIsNoZombieCreatesAZombieAsItDies(t *testing.T) {
	t.Parallel()

	g := assimilated(t, "Headless Rider")

	mustCastAndResolve(t, g, "Rout")

	if got := countNamed(g, 0, "Zombie Token"); got != 1 {
		t.Errorf("player 0 has %d Zombie tokens, want 1", got)
	}
}
