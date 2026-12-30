package engine_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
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

// TestRule401_2_NobodySeesALibraryAndAnybodyCountsIt checks that with no effect showing a top card, no player's view of a library, their own included, lists more than the number of its cards (401.2, 401.3).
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
// Nor does it give any mode to cast it with.
func TestRule708_2a_AFaceDownPermanentReadsWithNoName(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, manifestSpell())
	manifested := manifest(t, g, "Dissenter's Deliverance")
	for p := range model.PlayerID(2) {
		o, ok := g.ViewOf(p).Object(manifested)
		if !ok || !o.FaceDown || o.Name != "" {
			t.Errorf("ViewOf(%d).Object(manifested) = %+v, %t, want a face-down object with no name", p, o, ok)
		}
		if got := g.ViewOf(p).CastOptions(manifested, engine.CastChoices{}); len(got.Modes) != 0 {
			t.Errorf("ViewOf(%d).CastOptions(manifested) = %+v, want none", p, got)
		}
	}
}

// TestRule402_3_NoOptionTellsWhichCardAnotherPlayerHolds checks that a player learns what they may do with a card of their hand, and nothing of a card in another player's hand (402.3)
// or in a library (401.2).
func TestRule402_3_NoOptionTellsWhichCardAnotherPlayerHolds(t *testing.T) {
	t.Parallel()

	const cycling = 1 // the index of the ability among Dissenter's Deliverance's
	g := mustStartAt(t, engine.Config{}, viewStart())
	v, held := g.ViewOf(0), g.Hand(0)[0]
	if own := v.CastOptions(held, engine.CastChoices{}); len(own.Modes) != 1 {
		t.Fatalf("CastOptions(own Dissenter's Deliverance) has %d modes, want 1", len(own.Modes))
	}
	if own := v.ActivationOptions(held, engine.AbilityAt(g, held, cycling), engine.CastChoices{}); len(own.Modes) != 1 {
		t.Fatalf("ActivationOptions(own Dissenter's Deliverance, cycling) has %d modes, want 1", len(own.Modes))
	}
	if _, err := v.CastCost(held, engine.CastChoices{Targets: oneEach(model.TargetObject(g.Permanents(1)[0]))}); err != nil {
		t.Fatalf("CastCost(own Dissenter's Deliverance at the Signet) returned unexpected error: %v", err)
	}
	tests := []struct {
		name string
		id   func(*engine.Game) model.ObjectID
	}{
		{name: "anothers_hand", id: func(g *engine.Game) model.ObjectID { return g.Hand(1)[0] }},
		{name: "own_library", id: func(g *engine.Game) model.ObjectID { return g.Library(0)[1] }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, viewStart())
			v, id := g.ViewOf(0), tc.id(g)
			if got := v.CastOptions(id, engine.CastChoices{}); len(got.Modes) != 0 {
				t.Errorf("CastOptions(%d) = %+v, want none", id, got)
			}
			if got := v.ActivationOptions(id, engine.AbilityAt(g, id, cycling), engine.CastChoices{}); len(got.Modes) != 0 {
				t.Errorf("ActivationOptions(%d, cycling) = %+v, want none", id, got)
			}
			_, err := v.CastCost(id, engine.CastChoices{})
			if refused, ok := errors.AsType[*spellcast.Error](err); !ok || refused.Stage != spellcast.StagePermission || !errors.Is(err, engine.ErrNoPermission) {
				t.Fatalf("CastCost(%d) returned error %v, want %v at the stage of permission", id, err, engine.ErrNoPermission)
			}
			// The absence of the name is the promise: the error must not tell which card it is.
			if strings.Contains(err.Error(), "Deliverance") {
				t.Errorf("CastCost(%d) returned error %v, want it without the card's name", id, err)
			}
		})
	}
}

// TestRule117_1_APlayerSeesTheirOwnActionsAlone checks that a player's view lists what they may do, which is nothing without priority (117.1).
func TestRule117_1_APlayerSeesTheirOwnActionsAlone(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, viewStart())
	forest := g.Hand(0)[1]
	playsForest := func(a engine.Action) bool { return a.Kind == engine.ActionKindPlayLand && a.Object == forest }
	if got := g.ViewOf(0).Actions(); !slices.ContainsFunc(got, playsForest) {
		t.Errorf("ViewOf(0).Actions() = %+v, want the Forest in hand to play among them", got)
	}
	if got := g.ViewOf(1).Actions(); len(got) != 0 {
		t.Errorf("ViewOf(1).Actions() = %+v, want none", got)
	}
}

// TestRule401_5_TheTopCardAStaticShowsIsSeenByThoseItSays checks who sees the top card of a library (401.5): the player who may look at theirs, Augur of Autumn's "you", sees it alone,
// and every player sees one a player plays with revealed, Garruk's Horde's "you". Nobody sees the card under it, nor the top card of another library.
func TestRule401_5_TheTopCardAStaticShowsIsSeenByThoseItSays(t *testing.T) {
	t.Parallel()

	tests := []struct {
		permanent string
		seenBy    []bool // by the viewer, the top card of player 0's library
	}{
		{permanent: "Augur of Autumn", seenBy: []bool{true, false}},
		{permanent: "Garruk's Horde", seenBy: []bool{true, true}},
	}
	for _, tc := range tests {
		t.Run(tc.permanent, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, topCardStart(engine.Permanent{Card: tc.permanent}))
			for viewer, seen := range tc.seenBy {
				v := g.ViewOf(model.PlayerID(viewer))
				wantTopCards(t, g, v, 0, seen)
				wantTopCards(t, g, v, 1, false)
			}
		})
	}
}

// TestRule401_5_TheTopCardIsHiddenOnceItsStaticIsGone checks that a top card is seen no more once the permanent that shows it has lost its abilities (611.3a, 613.1f).
func TestRule401_5_TheTopCardIsHiddenOnceItsStaticIsGone(t *testing.T) {
	t.Parallel()

	for _, permanent := range []string{"Augur of Autumn", "Garruk's Horde"} {
		t.Run(permanent, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, topCardStart(engine.Permanent{Card: permanent}, engine.Permanent{Card: "Humility"}))
			wantTopCards(t, g, g.ViewOf(0), 0, false)
			wantTopCards(t, g, g.ViewOf(1), 0, false)
		})
	}
}

// TestRule401_5_TheControllerOfTheStaticIsItsYou checks that the top card shown is that of the library of the permanent's controller, its "you" (109.5),
// who changes with its control: Act of Treason gives Augur of Autumn or Garruk's Horde to player 1.
func TestRule401_5_TheControllerOfTheStaticIsItsYou(t *testing.T) {
	t.Parallel()

	tests := []struct {
		permanent string
		others    bool // the other players see the top card too
	}{
		{permanent: "Augur of Autumn", others: false},
		{permanent: "Garruk's Horde", others: true},
	}
	for _, tc := range tests {
		t.Run(tc.permanent, func(t *testing.T) {
			t.Parallel()

			s := topCardStart(engine.Permanent{Card: tc.permanent})
			s.Active, s.Players[1].Hand = 1, []string{"Act of Treason"}
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1},
				engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1})
			g := mustStartAt(t, engine.Config{}, s)
			for _, land := range g.Permanents(1) {
				mustTapForMana(t, g, 1, land)
			}
			if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(g.Permanents(0)[0]))}); err != nil {
				t.Fatalf("CastSpell(1, Act of Treason) returned unexpected error: %v", err)
			}
			passAll(g)

			wantTopCards(t, g, g.ViewOf(1), 1, true)
			wantTopCards(t, g, g.ViewOf(1), 0, false)
			wantTopCards(t, g, g.ViewOf(0), 1, tc.others)
			wantTopCards(t, g, g.ViewOf(0), 0, false)
		})
	}
}

// TestRule401_5_TheNextCardIsSeenOnceTheTopCardIsDrawn checks that the card shown is the one on top at each read: once it is drawn, the next one, and none of an empty library.
func TestRule401_5_TheNextCardIsSeenOnceTheTopCardIsDrawn(t *testing.T) {
	t.Parallel()

	s := topCardStart(engine.Permanent{Card: "Augur of Autumn"})
	s.Step = model.StepUpkeep
	g := mustStartAt(t, engine.Config{}, s)
	v := g.ViewOf(0)
	for _, turn := range []int{3, 5} {
		top := g.Library(0)[len(g.Library(0))-1]
		mustPassUntil(t, g, turn, model.StepDraw)
		if _, ok := v.Object(top); ok {
			t.Errorf("ViewOf(0).Object(%d), the card drawn as it was in the library, returned ok = true, want false", top)
		}
		wantTopCards(t, g, v, 0, true)
		wantTopCards(t, g, g.ViewOf(1), 0, false)
	}
	if got := v.Library(0); len(got) != 0 {
		t.Errorf("ViewOf(0).Library(0) = %v once its last card is drawn, want none", got)
	}
}

// topCardStart is a start of the main phase of player 0, of two players who each have a Forest under a Grizzly Bears in their library, with the permanents,
// which enter under player 0.
func topCardStart(permanents ...engine.Permanent) engine.Start {
	player := engine.PlayerStart{Life: 20, Library: []string{"Forest", "Grizzly Bears"}}
	return engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{player, player}, Battlefield: permanents}
}

// wantTopCards reports an error unless the view of the library of player p shows its top card as seen says, and no other card of it.
func wantTopCards(t *testing.T, g *engine.Game, v engine.PlayerView, p model.PlayerID, seen bool) {
	t.Helper()

	library := g.Library(p)
	want := make([]model.ObjectID, len(library))
	if len(library) > 0 && seen {
		want[len(want)-1] = library[len(library)-1]
	}
	if diff := cmp.Diff(want, v.Library(p)); diff != "" {
		t.Errorf("Library(%d) of a view mismatch (-want +got):\n%s", p, diff)
	}
	if len(library) == 0 {
		return
	}
	if _, ok := v.Object(library[len(library)-1]); ok != seen {
		t.Errorf("Object(the top card of player %d's library) of a view returned ok = %t, want %t", p, ok, seen)
	}
}

// TestPlayerViewHasEveryReadOfGame checks that each exported method of Game is one of PlayerView too, or is listed with why a view leaves it out (#113):
// a read added to the game alone would have a consumer fall back on the referee's.
func TestPlayerViewHasEveryReadOfGame(t *testing.T) {
	t.Parallel()

	const (
		act    = "an act, which a player does on the game"
		hidden = "tells the order of the libraries and the random state"
		driver = "read by what drives the game"
	)
	leftOut := map[string]string{
		"ActivateAbility": act, "Answer": act, "CastSpell": act, "Concede": act, "DeclareAttackers": act, "DeclareBlockers": act,
		"PassPriority": act, "Perform": act, "PlayLand": act, "PlayLandAs": act, "TapForMana": act,
		"Clone": hidden, "Fingerprint": hidden,
		"SetChooser": driver, "Question": driver, "IsOver": driver, "Winner": driver,
		"ViewOf": "makes the view",
	}
	methods := mustReadExportedMethods(t)
	for _, name := range methods["Game"] {
		if _, listed := leftOut[name]; listed == slices.Contains(methods["PlayerView"], name) {
			t.Errorf("Game.%s: listed as left out = %t, want it either listed or a method of PlayerView", name, listed)
		}
	}
	for name := range leftOut {
		if !slices.Contains(methods["Game"], name) {
			t.Errorf("%s is listed as left out of PlayerView, want a method of Game", name)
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

// mustReadExportedMethods returns the names of the exported methods the files of the package declare, its tests' own left out, by the name of the receiver's type.
func mustReadExportedMethods(t *testing.T) map[string][]string {
	t.Helper()

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("Glob(*.go) returned unexpected error: %v", err)
	}
	methods := map[string][]string{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("ParseFile(%s) returned unexpected error: %v", name, err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !fn.Name.IsExported() {
				continue
			}
			receiver := fn.Recv.List[0].Type
			if pointer, ok := receiver.(*ast.StarExpr); ok {
				receiver = pointer.X
			}
			if named, ok := receiver.(*ast.Ident); ok {
				methods[named.Name] = append(methods[named.Name], fn.Name.Name)
			}
		}
	}
	return methods
}
