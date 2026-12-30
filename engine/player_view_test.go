package engine_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule402_3_APlayerSeesTheirHandAndCountsTheOthers checks that a player's view of a hand lists their own cards, and only the number of another player's (402.3).
func TestRule402_3_APlayerSeesTheirHandAndCountsTheOthers(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, viewStart())
	for p := range model.PlayerID(2) {
		v := g.ViewOf(p)
		if diff := cmp.Diff(g.Hand(p), v.Hand(p)); diff != "" {
			t.Errorf("ViewOf(%d).Hand(%[1]d) mismatch (-want +got):\n%s", p, diff)
		}
		if diff := cmp.Diff([]model.ObjectID{0, 0}, v.Hand(1-p)); diff != "" {
			t.Errorf("ViewOf(%d).Hand(%d) mismatch (-want +got):\n%s", p, 1-p, diff)
		}
	}
}

// TestRule401_2_NobodySeesALibraryAndAnybodyCountsIt checks that no player's view of a library, their own included, lists more than the number of its cards (401.2, 401.3).
func TestRule401_2_NobodySeesALibraryAndAnybodyCountsIt(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, viewStart())
	want := [][]model.ObjectID{{0, 0}, {0, 0, 0}} // by the library's owner
	for viewer := range model.PlayerID(2) {
		for p := range model.PlayerID(2) {
			if diff := cmp.Diff(want[p], g.ViewOf(viewer).Library(p)); diff != "" {
				t.Errorf("ViewOf(%d).Library(%d) mismatch (-want +got):\n%s", viewer, p, diff)
			}
		}
	}
	if got := g.Library(0)[0]; got == 0 {
		t.Errorf("Library(0)[0] = 0 once viewed, want the referee's read unchanged")
	}
}

// TestRule400_2_APlayerReadsTheObjectsTheySee checks that a player reads the objects of the public zones and the cards of their hand, and nothing of those in the hidden zones they may not look at (400.2).
func TestRule400_2_APlayerReadsTheObjectsTheySee(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   func(*engine.Game) model.ObjectID
		want bool
	}{
		{name: "own_hand", id: func(g *engine.Game) model.ObjectID { return g.Hand(0)[0] }, want: true},
		{name: "anothers_hand", id: func(g *engine.Game) model.ObjectID { return g.Hand(1)[0] }, want: false},
		{name: "own_library", id: func(g *engine.Game) model.ObjectID { return g.Library(0)[1] }, want: false},
		{name: "anothers_library", id: func(g *engine.Game) model.ObjectID { return g.Library(1)[2] }, want: false},
		{name: "anothers_graveyard", id: func(g *engine.Game) model.ObjectID { return g.Graveyard(1)[0] }, want: true},
		{name: "anothers_permanent", id: func(g *engine.Game) model.ObjectID { return g.Permanents(1)[0] }, want: true},
		{name: "no_object", id: func(*engine.Game) model.ObjectID { return 0 }, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, viewStart())
			id := tc.id(g)
			got, ok := g.ViewOf(0).Object(id)
			if ok != tc.want {
				t.Errorf("ViewOf(0).Object(%d) returned ok = %t, want %t", id, ok, tc.want)
			}
			if want := objectIfSeen(g, id, tc.want); !cmp.Equal(got, want, objectValues()) {
				t.Errorf("ViewOf(0).Object(%d) = %+v, want %+v", id, got, want)
			}
		})
	}
}

// TestRule402_3_ACardPlayedFromAHandIsSeenWhereItWentNotAsItWasInTheHand checks that a card played from a hand stays unseen by the others as it was there (608.2h),
// and is seen by them as the new object it is on the battlefield (400.7).
func TestRule402_3_ACardPlayedFromAHandIsSeenWhereItWentNotAsItWasInTheHand(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, viewStart())
	held := g.Hand(0)[1]
	land, err := g.PlayLand(0, held)
	if err != nil {
		t.Fatalf("PlayLand(0, Forest) returned unexpected error: %v", err)
	}
	if _, ok := g.ViewOf(0).Object(held); !ok {
		t.Errorf("ViewOf(0).Object(%d), the card its holder played, returned ok = false, want true", held)
	}
	if _, ok := g.ViewOf(1).Object(held); ok {
		t.Errorf("ViewOf(1).Object(%d), the card as another held it, returned ok = true, want false", held)
	}
	if _, ok := g.ViewOf(1).Object(land); !ok {
		t.Errorf("ViewOf(1).Object(%d), the land on the battlefield, returned ok = false, want true", land)
	}
}

// TestRule708_2a_AFaceDownPermanentReadsWithNoName checks that the view of each player reads a manifested card with no name (708.2a, 701.40a).
func TestRule708_2a_AFaceDownPermanentReadsWithNoName(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	manifested := manifest(t, g, "Dissenter's Deliverance")
	for p := range model.PlayerID(2) {
		o, ok := g.ViewOf(p).Object(manifested)
		if !ok || !o.FaceDown || o.Name != "" {
			t.Errorf("ViewOf(%d).Object(manifested) = %+v, %t, want a face-down object with no name", p, o, ok)
		}
	}
}

// viewStart is a start of the main phase of player 0, of two players who each have Dissenter's Deliverance, which targets an artifact and has cycling, and a Forest in hand,
// and the Deliverance on top of a Forest in their library;
// player 1 has one more Forest in theirs, controls an Arcane Signet and has the Deliverance in their graveyard.
func viewStart() engine.Start {
	player := engine.PlayerStart{Life: 20, Hand: []string{"Dissenter's Deliverance", "Forest"}, Library: []string{"Forest", "Dissenter's Deliverance"}}
	other := player
	other.Library = []string{"Forest", "Forest", "Dissenter's Deliverance"}
	other.Graveyard = []string{"Dissenter's Deliverance"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{player, other},
		Battlefield: []engine.Permanent{{Card: "Arcane Signet", Owner: 1, EnteredUnder: 1}},
	}
}

// objectIfSeen returns what the game reads of the object, or the zero Object for one that isn't seen.
func objectIfSeen(g *engine.Game, id model.ObjectID, seen bool) engine.Object {
	if !seen {
		return engine.Object{}
	}
	o, _ := g.Object(id)
	return o
}
