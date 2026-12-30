package cards_test

import "testing"

// TestWelcomingVampireDrawsOnceEachTurnForSmallCreaturesOfYoursEntering checks "Whenever one or more other creatures you control with power 2 or less enter, draw a card.
// This ability triggers only once each turn.".
func TestWelcomingVampireDrawsOnceEachTurnForSmallCreaturesOfYoursEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears", "Grizzly Bears"}, with(forests(4), "Welcoming Vampire")...))
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := len(g.Library(0)); got != library-1 {
		t.Errorf("library after two Bears entered = %d cards, want %d", got, library-1)
	}
}

// TestWelcomingVampireDrawsOnceThoughPanharmoniconHasItTriggerAnAdditionalTime checks "only once each turn" beside "that ability triggers an additional time" (603.2d).
func TestWelcomingVampireDrawsOnceThoughPanharmoniconHasItTriggerAnAdditionalTime(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(forests(2), "Welcoming Vampire", "Panharmonicon")...))
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := len(g.Library(0)); got != library-1 {
		t.Errorf("library after the Bears entered = %d cards, want %d", got, library-1)
	}
}

// TestWelcomingVampireDrawsNothingForABiggerCreature checks "power 2 or less": a creature that didn't have it trigger doesn't use it up.
func TestWelcomingVampireDrawsNothingForABiggerCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Hill Giant", "Grizzly Bears"}, with(forests(6), "Welcoming Vampire", "Mountain")...))
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Hill Giant")
	if got := len(g.Library(0)); got != library {
		t.Fatalf("library after a 3/3 entered = %d cards, want %d", got, library)
	}
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := len(g.Library(0)); got != library-1 {
		t.Errorf("library after the Bears entered = %d cards, want %d", got, library-1)
	}
}

// TestWelcomingVampireDrawsNothingForItselfOrAnOpponentsCreature checks "other creatures you control": neither its own entering nor an opponent's Grizzly Bears.
func TestWelcomingVampireDrawsNothingForItselfOrAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	t.Run("itself", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, mainPhase([]string{"Welcoming Vampire"}, permanentsNamed("Plains", "Plains", "Plains")...))
		library := len(g.Library(0))

		mustCastAndResolve(t, g, "Welcoming Vampire")

		if got := len(g.Library(0)); got != library {
			t.Errorf("library after it entered = %d cards, want %d", got, library)
		}
	})
	t.Run("opponents_creature", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, opponentsTurn("Grizzly Bears", []string{"Forest", "Forest"}, "Welcoming Vampire"))
		library := len(g.Library(0))

		mustOpponentCastAndResolve(t, g)

		if got := len(g.Library(0)); got != library {
			t.Errorf("library after the opponent's Bears entered = %d cards, want %d", got, library)
		}
	})
}
