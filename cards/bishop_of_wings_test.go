package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestBishopOfWingsGainsFourLifeForAnAngelOfYoursEntering checks "Whenever an Angel you control enters, you gain 4 life.".
func TestBishopOfWingsGainsFourLifeForAnAngelOfYoursEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Segovian Angel"}, permanentsNamed("Bishop of Wings", "Plains")...))

	mustCastAndResolve(t, g, "Segovian Angel")

	if got := mustPlayer(t, g, 0).Life; got != 24 {
		t.Errorf("Player(0).Life = %d, want 24", got)
	}
}

// TestBishopOfWingsGainsNothingForWhatIsNoAngel checks "an Angel": another creature entering gains no life.
func TestBishopOfWingsGainsNothingForWhatIsNoAngel(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Bishop of Wings", "Forest", "Forest")...))

	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
}

// TestBishopOfWingsGainsNothingForAnOpponentsAngel checks "you control".
func TestBishopOfWingsGainsNothingForAnOpponentsAngel(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Segovian Angel", []string{"Plains"}, "Bishop of Wings"))

	mustOpponentCastAndResolve(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
}

// TestBishopOfWingsMakesASpiritForEachAngelOfYoursThatDies checks "Whenever an Angel you control dies, create a 1/1 white Spirit creature token with
// flying.": neither another creature of yours nor an opponent's Angel.
func TestBishopOfWingsMakesASpiritForEachAngelOfYoursThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, routStart(with(theirs("Serra Angel"), "Bishop of Wings", "Segovian Angel", "Grizzly Bears")...))

	mustCastAndResolve(t, g, "Rout")

	if got := countNamed(g, 0, "Spirit Token"); got != 1 {
		t.Fatalf("player 0 controls %d Spirit tokens, want 1", got)
	}
	spirit := mustPermanentNamed(t, g, 0, "Spirit Token")
	if got := [2]int{spirit.Power, spirit.Toughness}; got != [2]int{1, 1} || !spirit.Keywords.Has(model.KeywordFlying) {
		t.Errorf("the Spirit is %v with %v, want a 1/1 with flying", got, spirit.Keywords)
	}
}
