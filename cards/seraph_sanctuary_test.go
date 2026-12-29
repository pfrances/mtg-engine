package cards_test

import "testing"

// TestSeraphSanctuaryGainsOneLifeAsItEnters checks "When this land enters, you gain 1 life.".
func TestSeraphSanctuaryGainsOneLifeAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Seraph Sanctuary"}))

	mustPlayLandAndResolve(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("Player(0).Life = %d, want 21", got)
	}
}

// TestSeraphSanctuaryGainsOneLifeForAnAngelOfYoursEntering checks "Whenever an Angel you control enters, you gain 1 life.".
func TestSeraphSanctuaryGainsOneLifeForAnAngelOfYoursEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Segovian Angel"}, permanentsNamed("Seraph Sanctuary", "Plains")...))

	mustCastAndResolve(t, g, "Segovian Angel")

	if got := mustPlayer(t, g, 0).Life; got != 21 {
		t.Errorf("Player(0).Life = %d, want 21", got)
	}
}

// TestSeraphSanctuaryGainsNothingForAnOpponentsAngelNorAnotherCreature checks "you control" and "Angel".
func TestSeraphSanctuaryGainsNothingForAnOpponentsAngelNorAnotherCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Segovian Angel", []string{"Plains"}, "Seraph Sanctuary"))
	mustOpponentCastAndResolve(t, g)
	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d after an opponent's Angel, want 20", got)
	}

	g = mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Seraph Sanctuary", "Forest", "Forest")...))
	mustCastAndResolve(t, g, "Grizzly Bears")
	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d after Grizzly Bears, want 20", got)
	}
}
