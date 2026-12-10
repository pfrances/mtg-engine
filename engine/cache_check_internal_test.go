package engine

import (
	"testing"

	"mtg-engine/cards"
	"mtg-engine/model"
)

// TestSampledCacheCheckFindsAStaleTable checks the check of the layer cache the daily simulation samples ([CheckLayerCacheEvery]): a table left stale,
// by a change the cache isn't told of, is found at the first read the sample checks, and not before, in the game and in a clone of it alike,
// so that a simulated game fails at the same read each time it is played. The white-box test leaves the table stale, which no act of a game does.
func TestSampledCacheCheckFindsAStaleTable(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		every int
		want  int // the read that panics
	}{
		{name: "every_read", every: 1, want: 1},
		{name: "one_read_in_4", every: 4, want: 4},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustFingerprintedGame(t)
			bears := g.Permanents(0)[0]
			g.battlefieldLayers()
			CheckLayerCacheEvery(g, tt.every)
			g.objects[bears].counters = g.objects[bears].counters.With(model.CounterKindPlusOnePlusOne, 1) // without telling the cache
			clone := g.Clone()

			for name, game := range map[string]*Game{"the game": g, "its clone": clone} {
				if got := staleRead(game); got != tt.want {
					t.Errorf("in %s, one cached read in %d checked: read %d of the stale table panicked, want read %d", name, tt.every, got, tt.want)
				}
			}
		})
	}
}

// TestSampledCacheCheckOutlivesAChoiceWaitedFor checks that a game that waited for a choice, and did its acts again from the game as it was kept
// before the sample was set ([Game.Answer]), still checks one read in every from its caches, not each one, as the simulated games wait for each of their choices:
// in one read in 1000, none of the first reads of a stale table is checked.
func TestSampledCacheCheckOutlivesAChoiceWaitedFor(t *testing.T) {
	t.Parallel()

	catalog, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	library := []string{"Forest", "Island", "Swamp", "Mountain", "Plains", "Forest", "Island", "Swamp"}
	g, err := NewGame(Config{Format: FormatNoCommander, Catalog: catalog, Chooser: waitingChooser{}, Players: []PlayerConfig{{Library: library}, {Library: library}}})
	if err != nil {
		t.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	if _, ok := g.Waiting(); !ok {
		t.Fatalf("Waiting() = false, want the mulligan the game waits for")
	}
	CheckLayerCacheEvery(g, 1000)
	for c, ok := g.Waiting(); ok; c, ok = g.Waiting() {
		chosen, _ := DefaultChooser{}.Choose(g, c)
		if err := g.Answer(chosen); err != nil {
			t.Fatalf("Answer(%v) returned unexpected error: %v", chosen, err)
		}
	}
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	g.battlefieldLayers()
	g.objects[bears].counters = g.objects[bears].counters.With(model.CounterKindPlusOnePlusOne, 1) // without telling the cache

	if got := staleRead(g); got != 0 {
		t.Errorf("one cached read in 1000 checked: read %d of the stale table panicked, want none of the first 10", got)
	}
}

// waitingChooser has the game wait for every choice.
type waitingChooser struct{}

func (waitingChooser) Choose(*Game, Choice) (chosen []int, now bool) { return nil, false }

// staleRead reads the table of the battlefield from the cache until a read panics, and returns that read's number, from 1; 0 if none of the first 10 does.
func staleRead(g *Game) int {
	for n := 1; n <= 10; n++ {
		if panicked(func() { g.battlefieldLayers() }) {
			return n
		}
	}
	return 0
}

func panicked(f func()) (did bool) {
	defer func() { did = recover() != nil }()
	f()
	return false
}
