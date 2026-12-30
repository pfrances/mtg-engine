package cards_test

import "testing"

// TestPanharmoniconHasYourAbilitiesTriggerAnAdditionalTime checks "If an artifact or creature entering causes a triggered ability of a permanent you control to
// trigger, that ability triggers an additional time.": Inspiring Overseer's gains 1 life twice.
func TestPanharmoniconHasYourAbilitiesTriggerAnAdditionalTime(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Inspiring Overseer"}, permanentsNamed("Panharmonicon", "Plains", "Plains", "Plains")...))
	library := len(g.Library(0))

	mustCastAndResolve(t, g, "Inspiring Overseer")

	if got, drawn := mustPlayer(t, g, 0).Life, library-len(g.Library(0)); got != 22 || drawn != 2 {
		t.Errorf("life = %d and cards drawn = %d, want 22 and 2", got, drawn)
	}
}

// TestPanharmoniconLeavesAnOpponentsAbilityAlone checks "a permanent you control": the ability of an opponent's Inspiring Overseer triggers once.
func TestPanharmoniconLeavesAnOpponentsAbilityAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Inspiring Overseer", []string{"Plains", "Plains", "Plains"}, "Panharmonicon"))
	library := len(g.Library(1))

	mustOpponentCastAndResolve(t, g)

	if got, drawn := mustPlayer(t, g, 1).Life, library-len(g.Library(1)); got != 21 || drawn != 1 {
		t.Errorf("opponent's life = %d and cards drawn = %d, want 21 and 1", got, drawn)
	}
}
