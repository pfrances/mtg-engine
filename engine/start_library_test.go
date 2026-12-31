package engine_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

// TestRule103_3_AShuffledLibrarysOrderComesFromTheGamesSeed checks that the order of a shuffled library, which no player knows (701.24a), is the one the game's seed gives.
func TestRule103_3_AShuffledLibrarysOrderComesFromTheGamesSeed(t *testing.T) {
	t.Parallel()

	written := fortyCards()
	order := func(seed uint64) []string {
		g := mustStartWithLibraries(t, seed, engine.NewLibrary(written...).Shuffled(), engine.Library{})
		return names(g, g.Library(0))
	}

	first := order(1)

	if diff := cmp.Diff(first, order(1)); diff != "" {
		t.Errorf("Library(0) of seed 1 differs from one game to the next (-first +second):\n%s", diff)
	}
	if cmp.Equal(first, order(2)) {
		t.Errorf("Library(0) = %v under seeds 1 and 2, want two orders", first)
	}
	if cmp.Equal(first, written) {
		t.Errorf("Library(0) = %v, the order written", first)
	}
	if diff := cmp.Diff(slices.Sorted(slices.Values(written)), slices.Sorted(slices.Values(first))); diff != "" {
		t.Errorf("the cards of Library(0) mismatch (-want +got):\n%s", diff)
	}
}

// TestRule103_3_OnlyAShuffledLibraryIsShuffled checks that a library as written stays as written, whichever player's the shuffled one is.
func TestRule103_3_OnlyAShuffledLibraryIsShuffled(t *testing.T) {
	t.Parallel()

	written := fortyCards()
	for p := range model.PlayerID(2) {
		libraries := []engine.Library{engine.NewLibrary(written...), engine.NewLibrary(written...)}
		libraries[p] = libraries[p].Shuffled()

		g := mustStartWithLibraries(t, 1, libraries[0], libraries[1])

		if cmp.Equal(names(g, g.Library(p)), written) {
			t.Errorf("Library(%d) is in the order written, want shuffled", p)
		}
		if diff := cmp.Diff(written, names(g, g.Library(1-p))); diff != "" {
			t.Errorf("Library(%d), player %d's being shuffled, mismatch (-want +got):\n%s", 1-p, p, diff)
		}
	}
}

// TestRule103_3_TwoShuffledLibrariesOfTheSameCardsHaveTwoOrders checks that each player's library is shuffled for itself (103.3): knowing one's order says nothing of the other's.
func TestRule103_3_TwoShuffledLibrariesOfTheSameCardsHaveTwoOrders(t *testing.T) {
	t.Parallel()

	library := engine.NewLibrary(fortyCards()...).Shuffled()
	g := mustStartWithLibraries(t, 1, library, library)

	if first := names(g, g.Library(0)); cmp.Equal(first, names(g, g.Library(1))) {
		t.Errorf("Library(0) and Library(1) = %v, want two orders", first)
	}
}

// TestRule701_24a_ALibraryWithAStatedTopIsShuffledUnderIt checks that stating cards on top of a shuffled library leaves the order of the others unknown (701.24a).
func TestRule701_24a_ALibraryWithAStatedTopIsShuffledUnderIt(t *testing.T) {
	t.Parallel()

	written := fortyCards()
	g := mustStartWithLibraries(t, 1, engine.NewLibrary(written...).Shuffled().WithTop("Opt"), engine.Library{})

	if under := names(g, g.Library(0))[:len(written)]; cmp.Equal(under, written) {
		t.Errorf("the cards of Library(0) under the stated top = %v, the order written", under)
	}
}

// TestRule701_20d_AShuffledStartsRevealedTopIsTheObjectTheStartLists checks that a start's library is shuffled before anything reveals its top card:
// with Garruk's Horde, which has its controller play with it revealed, no card revealed is reordered, which would make it a new object (701.20d, 401.6).
func TestRule701_20d_AShuffledStartsRevealedTopIsTheObjectTheStartLists(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Seed: 1}, engine.Start{Turn: 3, Active: 0, Step: model.StepPrecombatMain,
		Battlefield: []engine.Permanent{{Card: "Garruk's Horde"}},
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island").Shuffled()},
			{Life: 20},
		},
	})

	if diff := cmp.Diff([]model.ObjectID{2}, g.Library(0)); diff != "" {
		t.Errorf("Library(0) mismatch (-want +got):\n%s", diff)
	}
}

// TestRule121_1_AStatedTopIsDrawnInItsOrder checks that the cards stated on top of a shuffled library are drawn from the last one stated (121.1), whatever the seed.
func TestRule121_1_AStatedTopIsDrawnInItsOrder(t *testing.T) {
	t.Parallel()

	rest := slices.Repeat([]string{"Island"}, 20)
	for seed := range uint64(5) {
		library := engine.NewLibrary(rest...).Shuffled().WithTop("Grizzly Bears", "Hill Giant")
		g := mustStartAt(t, engine.Config{Seed: seed}, engine.Start{Turn: 2, Active: 0, Step: model.StepDraw, Players: []engine.PlayerStart{
			{Life: 20, Library: library},
			{Life: 20, Library: engine.NewLibrary(rest...)},
		}})

		if diff := cmp.Diff([]string{"Hill Giant"}, names(g, g.Hand(0))); diff != "" {
			t.Errorf("Hand(0) under seed %d after the first draw mismatch (-want +got):\n%s", seed, diff)
		}
		mustPassUntil(t, g, 4, model.StepPrecombatMain)
		if diff := cmp.Diff([]string{"Hill Giant", "Grizzly Bears"}, names(g, g.Hand(0))); diff != "" {
			t.Errorf("Hand(0) under seed %d after the second draw mismatch (-want +got):\n%s", seed, diff)
		}
	}
}

// TestNewGameAtComesToTheSameLibraryInEitherOrderOfCalls checks that a library shuffled then given a top is the one given a top then shuffled:
// a library states facts, which don't depend on the order they are stated in (#246).
func TestNewGameAtComesToTheSameLibraryInEitherOrderOfCalls(t *testing.T) {
	t.Parallel()

	written := engine.NewLibrary(fortyCards()...)
	a := mustStartWithLibraries(t, 7, written.Shuffled().WithTop("Opt", "Humility"), engine.Library{})
	b := mustStartWithLibraries(t, 7, written.WithTop("Opt", "Humility").Shuffled(), engine.Library{})

	if diff := cmp.Diff(a.Library(0), b.Library(0)); diff != "" {
		t.Errorf("Library(0) mismatch (-shuffled then topped +topped then shuffled):\n%s", diff)
	}
	if diff := cmp.Diff(names(a, a.Library(0)), names(b, b.Library(0))); diff != "" {
		t.Errorf("the names of Library(0) mismatch (-shuffled then topped +topped then shuffled):\n%s", diff)
	}
}

// TestNewGameAtPutsASecondTopAboveTheFirst checks that each [engine.Library.WithTop] states cards above those already there, and leaves the library it was called on as it was (#246).
func TestNewGameAtPutsASecondTopAboveTheFirst(t *testing.T) {
	t.Parallel()

	base := engine.NewLibrary("Island").WithTop("Forest", "Swamp").WithTop("Opt") // two calls, which leave room behind the third card
	first, second := base.WithTop("Mountain"), base.WithTop("Plains")

	g := mustStartWithLibraries(t, 1, first, second)

	if diff := cmp.Diff([]string{"Island", "Forest", "Swamp", "Opt", "Mountain"}, names(g, g.Library(0))); diff != "" {
		t.Errorf("Library(0) mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"Island", "Forest", "Swamp", "Opt", "Plains"}, names(g, g.Library(1))); diff != "" {
		t.Errorf("Library(1) mismatch (-want +got):\n%s", diff)
	}
}

// TestNewGameAtGivesALibrarysObjectsTheIDsOfItsList checks that the objects of a shuffled library take their IDs in the order listed, the stated top last,
// wherever the shuffle put them (#246).
func TestNewGameAtGivesALibrarysObjectsTheIDsOfItsList(t *testing.T) {
	t.Parallel()

	written := fortyCards()
	g := mustStartWithLibraries(t, 1, engine.NewLibrary(written...).Shuffled().WithTop("Opt"), engine.Library{})

	if diff := cmp.Diff(append(written, "Opt"), names(g, slices.Sorted(slices.Values(g.Library(0))))); diff != "" {
		t.Errorf("Library(0) in the order of its IDs mismatch (-want +got):\n%s", diff)
	}
}

// TestNewGameAtShuffledStartIsOneGameToACloneAndToTheReplay checks that a clone draws what the game draws, and that each of its acts done again,
// as the test checks do, comes to the same game (#246).
func TestNewGameAtShuffledStartIsOneGameToACloneAndToTheReplay(t *testing.T) {
	t.Parallel()

	library := engine.NewLibrary(fortyCards()...).Shuffled()
	g := mustStartAt(t, engine.Config{Seed: 3}, engine.Start{Turn: 2, Active: 0, Step: model.StepUpkeep, Players: []engine.PlayerStart{
		{Life: 20, Library: library},
		{Life: 20, Library: library},
	}})

	clone := g.Clone()
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustPassUntil(t, clone, 3, model.StepPrecombatMain)

	for p := range model.PlayerID(2) {
		if got := len(g.Hand(p)); got != 1 {
			t.Errorf("len(Hand(%d)) = %d, want 1", p, got)
		}
		if diff := cmp.Diff(names(g, g.Hand(p)), names(clone, clone.Hand(p))); diff != "" {
			t.Errorf("Hand(%d) mismatch (-game +clone):\n%s", p, diff)
		}
		if diff := cmp.Diff(names(g, g.Library(p)), names(clone, clone.Library(p))); diff != "" {
			t.Errorf("Library(%d) mismatch (-game +clone):\n%s", p, diff)
		}
	}
}

// TestRule401_2_NoPlayerSeesACardOfAStartsLibrary checks that no player sees a card of a library of a start, neither a shuffled one nor the cards stated on top of it:
// nobody is told of them, so a view gives no object ID, nor a name.
func TestRule401_2_NoPlayerSeesACardOfAStartsLibrary(t *testing.T) {
	t.Parallel()

	g := mustStartWithLibraries(t, 1, engine.NewLibrary("Island", "Forest").Shuffled().WithTop("Opt"), engine.NewLibrary("Swamp"))

	for viewer := range model.PlayerID(2) {
		v := g.ViewOf(viewer)
		if diff := cmp.Diff([]model.ObjectID{0, 0, 0}, v.Library(0)); diff != "" {
			t.Errorf("ViewOf(%d).Library(0) mismatch (-want +got):\n%s", viewer, diff)
		}
		if diff := cmp.Diff([]model.ObjectID{0}, v.Library(1)); diff != "" {
			t.Errorf("ViewOf(%d).Library(1) mismatch (-want +got):\n%s", viewer, diff)
		}
		for _, id := range g.Library(0) {
			if o, ok := v.Object(id); ok {
				t.Errorf("ViewOf(%d).Object(%d) = %q, want no object", viewer, id, o.Name)
			}
		}
	}
}

// TestRule903_3_ACommanderListedInAShuffledLibraryIsTheCommander checks that a commander listed in a shuffled library is that card, and no other one is made for it.
func TestRule903_3_ACommanderListedInAShuffledLibraryIsTheCommander(t *testing.T) {
	t.Parallel()

	const commander = "Tobias Andrion"
	cards := append(slices.Repeat([]string{"Island"}, 9), commander)
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander, Seed: 1}, engine.Start{Turn: 3, Active: 0, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 40, Library: engine.NewLibrary(cards...).Shuffled(), Commanders: []engine.Commander{{Card: commander}}},
		{Life: 40, Commanders: []engine.Commander{{Card: commander}}},
	}})

	var commanders []string
	for _, id := range g.Library(0) {
		if o, _ := g.Object(id); o.Commander {
			commanders = append(commanders, o.Name)
		}
	}
	if diff := cmp.Diff([]string{commander}, commanders); diff != "" {
		t.Errorf("the commanders in Library(0) mismatch (-want +got):\n%s", diff)
	}
	if got := len(g.CommandZone(0)); got != 0 {
		t.Errorf("len(CommandZone(0)) = %d, want 0", got)
	}
}

// TestNewGameAtReadsTheZeroLibraryAsEmpty checks that a player given no library has an empty one (#246).
func TestNewGameAtReadsTheZeroLibraryAsEmpty(t *testing.T) {
	t.Parallel()

	g := mustStartWithLibraries(t, 1, engine.Library{}, engine.Library{}.Shuffled())

	for p := range model.PlayerID(2) {
		if got := g.Library(p); len(got) != 0 {
			t.Errorf("Library(%d) = %v, want none", p, got)
		}
	}
}

// TestNewLibraryCopiesItsCards checks that changing the slices a library was made of changes nothing of it (#246).
func TestNewLibraryCopiesItsCards(t *testing.T) {
	t.Parallel()

	cards, top := []string{"Island"}, []string{"Forest"}
	library := engine.NewLibrary(cards...).WithTop(top...)
	cards[0], top[0] = "Swamp", "Plains"

	g := mustStartWithLibraries(t, 1, library, engine.Library{})

	if diff := cmp.Diff([]string{"Island", "Forest"}, names(g, g.Library(0))); diff != "" {
		t.Errorf("Library(0) mismatch (-want +got):\n%s", diff)
	}
}

// fortyCards returns forty distinct cards of the fixtures.
func fortyCards() []string {
	var names []string
	for _, c := range testcards.All()[:40] {
		names = append(names, c.Front().Name)
	}
	return names
}

// mustStartWithLibraries starts a two-player game of the seed at player 0's main phase, where each player has their library.
func mustStartWithLibraries(t *testing.T, seed uint64, first, second engine.Library) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{Seed: seed}, engine.Start{Turn: 3, Active: 0, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 20, Library: first},
		{Life: 20, Library: second},
	}})
}
