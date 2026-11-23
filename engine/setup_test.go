package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule103_3_LibrariesAreShuffledFromTheSeed checks 103.3: each player's library is shuffled as the game starts,
// from the game's seed, so that the same seed shuffles the same way and another seed differently.
func TestRule103_3_LibrariesAreShuffledFromTheSeed(t *testing.T) {
	t.Parallel()

	library := []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Sol Ring", "Opt", "Ponder", "Mana Leak", "Hill Giant"}
	config := func(seed uint64) engine.Config {
		return engine.Config{Seed: seed, Players: []engine.PlayerConfig{{Library: library}, {Library: library}}}
	}
	order := func(seed uint64) []string {
		g := mustNewGameFrom(t, config(seed))
		return names(g, engine.Library(g, 0))
	}

	first, again, other := order(1), order(1), order(2)

	if !slices.Equal(first, again) {
		t.Errorf("library order with seed 1 = %q, then %q, want the same", first, again)
	}
	if slices.Equal(first, other) {
		t.Errorf("library order with seeds 1 and 2 = %q for both, want different orders", first)
	}
	sorted, want := slices.Sorted(slices.Values(first)), slices.Sorted(slices.Values(library))
	if !slices.Equal(sorted, want) {
		t.Errorf("library cards = %q, want %q in some order", first, library)
	}
}

// TestCloneSharesNothingWithTheOriginal checks that what happens in a game's clone doesn't happen in the game.
func TestCloneSharesNothingWithTheOriginal(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t) // player 0 holds the Island they drew
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	clone := g.Clone()

	island := mustPlayIsland(t, clone)
	mustTapForMana(t, clone, 0, island)
	mustCastWithFloatingMana(t, clone, 0, "Opt")

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) of the original = %q, want %q", got, want)
	}
	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) of the original = %q, want %q", got, want)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() of the original = %q, want empty", names(g, got))
	}
	if got, want := names(clone, clone.Stack()), []string{"Opt"}; !slices.Equal(got, want) {
		t.Errorf("Stack() of the clone = %q, want %q", got, want)
	}
	if got, want := permanentNames(clone, 0), []string{"Grizzly Bears", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) of the clone = %q, want %q", got, want)
	}
}
