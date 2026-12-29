package cards_test

import "testing"

// TestDazzlingAngelGainsOneLifeForAnotherCreatureOfYoursEntering checks "Whenever another creature you control enters, you gain 1 life.".
func TestDazzlingAngelGainsOneLifeForAnotherCreatureOfYoursEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Dazzling Angel", "Forest", "Forest")...))

	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("Player(0).Life = %d, want 21", got)
	}
}

// TestDazzlingAngelGainsNothingAsItEntersItself checks "another".
func TestDazzlingAngelGainsNothingAsItEntersItself(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Dazzling Angel"}, permanentsNamed("Plains", "Plains", "Plains")...))

	mustCastAndResolve(t, g, "Dazzling Angel")

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
}

// TestDazzlingAngelGainsNothingForAnOpponentsCreature checks "you control".
func TestDazzlingAngelGainsNothingForAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Grizzly Bears", []string{"Forest", "Forest"}, "Dazzling Angel"))

	mustOpponentCastAndResolve(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
}

// TestDazzlingAngelGainsNothingForALandOfYoursEntering checks "creature".
func TestDazzlingAngelGainsNothingForALandOfYoursEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Forest"}, permanentsNamed("Dazzling Angel")...))

	mustPlayLandAndResolve(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
}
