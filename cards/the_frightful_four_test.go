package cards_test

import (
	"testing"
)

// TestTheFrightfulFourChargesAnOpponentsFirstNoncreatureSpell checks "Whenever an opponent casts their first noncreature spell each turn, that player loses
// life equal to that spell's mana value.": a creature spell before it doesn't count, and the second noncreature spell costs nothing.
func TestTheFrightfulFourChargesAnOpponentsFirstNoncreatureSpell(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Hedron Archive", []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}, "The Frightful Four")
	s.Players[1].Hand = []string{"Grizzly Bears", "Hedron Archive", "Mind Stone"}
	g := mustGameAt(t, s)

	for i, want := range []int{20, 16, 16} {
		mustOpponentCastAndResolve(t, g)
		if got := lifeOfEach(g); got[0] != 20 || got[1] != want {
			t.Errorf("after the opponent's spell %d, life totals = %v, want [20 %d]", i+1, got, want)
		}
	}
}

// TestTheFrightfulFourChargesNoSpellOfYours checks "an opponent".
func TestTheFrightfulFourChargesNoSpellOfYours(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mind Stone"}, with(lands("Forest", 2), "The Frightful Four")...))

	mustCastAndResolve(t, g, "Mind Stone")

	if got := lifeOfEach(g); got[0] != 20 || got[1] != 20 {
		t.Errorf("life totals = %v, want [20 20]", got)
	}
}
