package cards_test

import "testing"

func TestSwampMosquitoPoisonsTheDefendingPlayerAsItAttacksAndIsntBlocked(t *testing.T) {
	t.Parallel()

	g, _, _ := mustAttackedGame(t, []string{"Swamp Mosquito"}, []string{"Grizzly Bears"})
	mustResolveStack(t, g)

	if got, want := g.PoisonCounters(1), 1; got != want {
		t.Errorf("PoisonCounters(1) = %d, want %d", got, want)
	}
}
