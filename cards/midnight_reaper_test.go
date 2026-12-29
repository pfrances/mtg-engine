package cards_test

import "testing"

// TestMidnightReaperDealsOneDamageAndDrawsForEachNontokenCreatureYouControlThatDies checks "Whenever a nontoken creature you control dies, this creature deals
// 1 damage to you and you draw a card.", itself included.
func TestMidnightReaperDealsOneDamageAndDrawsForEachNontokenCreatureYouControlThatDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, routStart(append(with(theirs("Severed Legion"), "Midnight Reaper", "Grizzly Bears"), severedLegionToken())...))

	mustCastAndResolve(t, g, "Rout")

	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
	if got := handSize(g); got != 2 {
		t.Errorf("player 0 has %d cards in hand, want 2", got)
	}
}

// TestMidnightReaperDealingPreventedDamageStillDraws checks "this creature deals 1 damage to you": it is damage and no life lost, so preventing it leaves your
// life as it was (120.3a, 615.1).
func TestMidnightReaperDealingPreventedDamageStillDraws(t *testing.T) {
	t.Parallel()

	start := routStart(permanentsNamed("Midnight Reaper", "Plains", "Plains", "Plains")...)
	start.Players[0].Hand = append(start.Players[0].Hand, "Eerie Interference") // {2}{W}
	g := mustGameAt(t, start)

	mustCastAndResolve(t, g, "Eerie Interference")
	mustCastAndResolve(t, g, "Rout")

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("Player(0).Life = %d, want 20", got)
	}
	if got := handSize(g); got != 1 {
		t.Errorf("player 0 has %d cards in hand, want 1", got)
	}
}
