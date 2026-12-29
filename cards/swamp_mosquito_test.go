package cards_test

import (
	"testing"

	"mtg-engine/model"
)

func TestSwampMosquitoPoisonsTheDefendingPlayerAsItAttacksAndIsntBlocked(t *testing.T) {
	t.Parallel()

	g, _, _ := mustAttackedGame(t, []string{"Swamp Mosquito"}, []string{"Grizzly Bears"})
	mustResolveStack(t, g)

	if got, want := mustPlayer(t, g, 1).Counters.Of(model.CounterKindPoison), 1; got != want {
		t.Errorf("Player(1).Counters.Of(CounterKindPoison) = %d, want %d", got, want)
	}
}
