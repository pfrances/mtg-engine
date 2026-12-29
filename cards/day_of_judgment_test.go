package cards_test

import "testing"

// TestDayOfJudgmentDestroysAllCreatures checks "Destroy all creatures.", whoever controls them.
func TestDayOfJudgmentDestroysAllCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Day of Judgment"}, with(theirs("Hill Giant"), "Plains", "Plains", "Plains", "Plains", "Grizzly Bears", "Marble Diamond")...))

	mustCastAndResolve(t, g, "Day of Judgment")

	if got := permanentsCount(g, "Hill Giant") + permanentsCount(g, "Grizzly Bears"); got != 0 {
		t.Errorf("%d creatures survived, want none", got)
	}
	if got := countNamed(g, 0, "Marble Diamond"); got != 1 {
		t.Errorf("player 0 controls %d Marble Diamonds, want 1", got)
	}
}
