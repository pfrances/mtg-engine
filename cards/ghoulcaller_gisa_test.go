package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGhoulcallerGisaCreatesAZombieForEachPowerOfTheSacrificed checks "{B}, {T}, Sacrifice another creature: Create X 2/2 black Zombie creature tokens, where X
// is the sacrificed creature's power.", read as it last existed.
func TestGhoulcallerGisaCreatesAZombieForEachPowerOfTheSacrificed(t *testing.T) {
	t.Parallel()

	brontodon := engine.Permanent{Card: "Thrashing Brontodon", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}
	g := mustGameAt(t, mainPhase(nil, with([]engine.Permanent{brontodon}, "Ghoulcaller Gisa", "Swamp")...))

	mustActivate(t, g, "Ghoulcaller Gisa", 0, sacrificing(mustPermanentNamed(t, g, 0, "Thrashing Brontodon").ID))
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Zombie Token"); got != 4 {
		t.Errorf("player 0 has %d Zombie tokens, want 4", got)
	}
}

// TestGhoulcallerGisaSacrificesAnotherCreatureYouControl checks what the cost can't name: Gisa herself and a creature of an opponent's.
func TestGhoulcallerGisaSacrificesAnotherCreatureYouControl(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		player model.PlayerID
		name   string
	}{
		{0, "Ghoulcaller Gisa"},
		{1, "Hill Giant"},
	} {
		g := mustGameAt(t, mainPhase(nil, with(theirs("Hill Giant"), "Ghoulcaller Gisa", "Swamp", "Grizzly Bears")...))
		gisa := mustPermanentNamed(t, g, 0, "Ghoulcaller Gisa").ID

		if err := g.ActivateAbility(0, gisa, 0, sacrificing(mustPermanentNamed(t, g, tc.player, tc.name).ID)); err == nil {
			t.Errorf("ActivateAbility(sacrificing %s) returned no error, want one", tc.name)
		}
	}
}
