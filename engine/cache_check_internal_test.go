package engine

import (
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestChecksAreEachGamesOwn checks that the checks of a game are its own (#248): of two games played side by side with the same table of the battlefield left stale,
// the one whose checks recompute each read is told of it, and goes on reading the stale table, while the one with no checks is told nothing.
// The white-box test leaves the table stale, which no act of a game does.
func TestChecksAreEachGamesOwn(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		recompute int
		want      bool
	}{
		{name: "checked", recompute: 1, want: true},
		{name: "unchecked", recompute: 0, want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var told reports
			g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: tt.recompute, Report: told.add})
			bears := g.Permanents(0)[0]
			g.world.Layers.BattlefieldLayers((*layersPort)(g))
			g.world.Objects.Object(bears).Counters = g.world.Objects.Object(bears).Counters.With(model.CounterKindPlusOnePlusOne, 1) // without telling the cache

			power := layers.RowOf(g.world.Layers.BattlefieldLayers((*layersPort)(g)), bears).Characteristics.Power
			if got := told.count(errRecomputed) > 0; got != tt.want {
				t.Errorf("with RecomputeEvery %d, told of the stale table: %t (%v), want %t", tt.recompute, got, told.all(), tt.want)
			}
			if power != 3 { // the Bears' 2, and the +1/+1 until end of turn, without the counter the cache wasn't told of
				t.Errorf("the power read from the stale table = %d, want 3: a check doesn't change what the game reads", power)
			}
		})
	}
}

// TestChecksSampleOneReadInEvery checks that the checks of a game recompute one read in RecomputeEvery from each cache, as the daily simulation samples them (#232, #248):
// a table left stale, by a change the cache isn't told of, is told at the first read the sample checks, and not before, in the game and in a clone of it alike,
// whose count goes on from the game's, so that a simulated game fails at the same read every time it is played.
func TestChecksSampleOneReadInEvery(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		every int
		want  int // the read after the clone that is told
	}{
		{name: "every_read", every: 1, want: 1},
		{name: "one_read_in_4", every: 4, want: 3}, // the clone's count goes on from its original's, which read once before
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var told reports
			g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: tt.every, Report: told.add})
			bears := g.Permanents(0)[0]
			g.world.Layers.BattlefieldLayers((*layersPort)(g))
			g.world.Objects.Object(bears).Counters = g.world.Objects.Object(bears).Counters.With(model.CounterKindPlusOnePlusOne, 1) // without telling the cache
			if got := staleRead(g, &told, tt.every); got == 0 {                                                                      // the sample counts from the read told
				t.Fatalf("one cached read in %d checked: none of the first %d reads of the stale table told", tt.every, tt.every)
			}
			g.world.Layers.BattlefieldLayers((*layersPort)(g)) // the first of the sample
			clone := g.Clone()

			for name, game := range map[string]*Game{"the game": g, "its clone": clone} {
				if got := staleRead(game, &told, 10); got != tt.want {
					t.Errorf("in %s, one cached read in %d checked: read %d of the stale table told, want read %d", name, tt.every, got, tt.want)
				}
			}
		})
	}
}

// TestChecksSampleAcrossAChoiceWaitedFor checks that a game that waited for a choice, and did its acts again from the game as it was kept ([Game.Answer]),
// still checks one read in RecomputeEvery from its caches, not each one, as the simulated games wait for each of their choices (#248):
// in one read in 1000, none of the first reads of a stale table is checked.
func TestChecksSampleAcrossAChoiceWaitedFor(t *testing.T) {
	t.Parallel()

	catalog, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	var told reports
	library := []string{"Forest", "Island", "Swamp", "Mountain", "Plains", "Forest", "Island", "Swamp"}
	g, err := NewGame(Config{
		Format: model.FormatNoCommander, Catalog: catalog, Chooser: unanswering{},
		Checks: Checks{RecomputeEvery: 1000, Report: told.add},
	}, []Deck{{Library: library}, {Library: library}})
	if err != nil {
		t.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	if _, ok := Waiting(g); !ok {
		t.Fatalf("Waiting() = false, want the mulligan the game waits for")
	}
	for c, ok := Waiting(g); ok; c, ok = Waiting(g) {
		chosen, _ := DefaultChooser{}.Choose(g.ViewOf(c.Player), c)
		if err := g.Answer(chosen); err != nil {
			t.Fatalf("Answer(%v) returned unexpected error: %v", chosen, err)
		}
	}
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	g.world.Layers.BattlefieldLayers((*layersPort)(g))
	g.world.Objects.Object(bears).Counters = g.world.Objects.Object(bears).Counters.With(model.CounterKindPlusOnePlusOne, 1) // without telling the cache

	if staleRead(g, &told, 1000) == 0 { // the sample counts from the read told
		t.Fatalf("one cached read in 1000 checked: none of the first 1000 reads of the stale table told")
	}
	if got := staleRead(g, &told, 10); got != 0 {
		t.Errorf("one cached read in 1000 checked: read %d of the stale table told, want none of the first 10", got)
	}
}

// staleRead reads the table of the battlefield from the cache until a read is told of, and returns that read's number, from 1; 0 if none of the first reads is.
func staleRead(g *Game, told *reports, reads int) int {
	before := told.count(errRecomputed)
	for n := 1; n <= reads; n++ {
		g.world.Layers.BattlefieldLayers((*layersPort)(g))
		if told.count(errRecomputed) > before {
			return n
		}
	}
	return 0
}

// TestChecksCompareAPermanentsCharacteristicsReadFromTheTable checks that a permanent's characteristics under a static ability that applies in a layer (613.1, 611.3a) are read from the table
// the layers keep of the battlefield, which the checks compare with the table computed again (#248): Dress Down's table left stale, by a +1/+1 counter put on the Bears
// without telling the cache, which no act of a game does, is told as the Bears are read.
func TestChecksCompareAPermanentsCharacteristicsReadFromTheTable(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	bears := g.Permanents(0)[0]
	PutOntoBattlefield(g, 0, "Dress Down")
	g.characteristics(bears)
	g.world.Objects.Object(bears).Counters = g.world.Objects.Object(bears).Counters.With(model.CounterKindPlusOnePlusOne, 1) // without telling the cache
	told.reset()

	g.characteristics(bears)
	if !told.recomputed() {
		t.Errorf("reading the Bears from a stale table told %v, want it told as recomputed, and nothing else", told.all())
	}
}

// TestChecksCompareTheCachedSummary checks that the checks compare the summary read from its cache with the one deduced again (#248): a summary left stale,
// by a change it isn't told of, is told as it is read. The white-box test changes a face by hand without telling the cache, which no act of a game does.
func TestChecksCompareTheCachedSummary(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	g.world.Layers.Summary((*layersPort)(g))
	g.world.Layers.FaceUp((*layersPort)(g), g.Permanents(0)[0]).Controls = true // without telling the cache
	told.reset()

	g.world.Layers.Summary((*layersPort)(g))
	if !told.recomputed() {
		t.Errorf("reading a stale summary told %v, want it told as recomputed, and nothing else", told.all())
	}
}

// TestChecksCompareCharacteristicsComputedAlone checks that the checks compare the characteristics of an object computed alone with its row of the table of the whole battlefield
// (613.1, 611.3a) (#248): Teferi, Mage of Zhalfir's face, told by hand that its static ability reaches no zone off the battlefield, as a catalog that missed it would,
// has a Grizzly Bears in its owner's hand computed alone, without the flash Teferi gives it, which the read is told of.
func TestChecksCompareCharacteristicsComputedAlone(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	teferi := PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
	g.world.Layers.FaceUp((*layersPort)(g), teferi).LayeredReach = model.NewZoneSet(model.ZoneBattlefield)
	g.world.Layers.Changed() // the summary is deduced again with the face as it is now
	bears := PutInHand(g, 0, "Grizzly Bears")[0]
	told.reset()

	g.characteristics(bears)
	if !told.recomputed() {
		t.Errorf("reading the Bears in hand under Teferi, as its reach isn't counted, told %v, want the characteristics computed alone told, and nothing else", told.all())
	}
}

// TestChecksCompareCharacteristicsReadTogether checks that the checks compare the characteristics of an object, read from the table it shares with the others leaving
// together, with the row computed for it alone (608.2h, 800.4a) (#248): player 1's Teferi, Mage of Zhalfir reaches their graveyard, which holds
// a Grizzly Bears card and Biotransference. Biotransference's card, compiled with its static ability functioning in the graveyard too, and told by hand
// that it affects no other object from there, as a catalog that missed it would, makes the Bears card an artifact in the table they share as player 1 leaves the game, and not in the Bears' own, which the read is told of.
func TestChecksCompareCharacteristicsReadTogether(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add}) // player 1's Grizzly Bears card is in their graveyard
	PutOntoBattlefield(g, 1, "Teferi, Mage of Zhalfir")
	forged, _ := g.catalog.Card("Biotransference")
	forged.Abilities = slices.Clone(forged.Abilities)
	static := forged.Abilities[0].(model.Static)
	static.Zones = model.NewZoneSet(model.ZoneBattlefield, model.ZoneGraveyard)
	forged.Abilities[0] = static
	entry := cardtext.Compile(model.Permanent(forged))
	entry.ReachesFromGraveyard = false
	zonechange.PutCard(&g.world, g.world.Objects.NewCard(entry, 1, false), model.ZoneGraveyard, 1)
	SetLife(g, 1, 0)
	told.reset()

	PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}
	if !told.recomputed() {
		t.Errorf("player 1 leaving the game with Biotransference functioning in their graveyard told %v, want the Bears card read together told, and nothing else", told.all())
	}
}
