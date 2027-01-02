package engine_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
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

// TestRule401_5_AStaticThatLostItsAbilitiesShowsNoTopCard checks that a permanent that has lost its abilities shows no top card (611.3a, 613.1f).
func TestRule401_5_AStaticThatLostItsAbilitiesShowsNoTopCard(t *testing.T) {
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
// who changes with its control: Act of Treason gives Augur of Autumn or Garruk's Horde to player 1. Those shown the former controller's go on seeing it (401.5).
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
			passAll(t, g)

			wantTopCards(t, g, g.ViewOf(1), 1, true)
			wantTopCards(t, g, g.ViewOf(1), 0, tc.others)
			wantTopCards(t, g, g.ViewOf(0), 1, tc.others)
			wantTopCards(t, g, g.ViewOf(0), 0, true)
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

// TestRule401_5_TheNewTopCardIsHiddenUntilTheSpellBecomesCast checks that the card under the one cast from the top of a library is seen by nobody while the spell is being cast,
// as its generic mana is chosen (601.2h), and by those Garruk's Horde or Augur of Autumn shows it to once it is cast (601.2i): whether it is cast by its choices or as listed,
// the choice being made at once or waited for.
func TestRule401_5_TheNewTopCardIsHiddenUntilTheSpellBecomesCast(t *testing.T) {
	t.Parallel()

	cast := func(g *engine.Game, id model.ObjectID) error { return g.CastSpell(0, id, engine.CastChoices{}) }
	tests := []struct {
		name       string
		permanents []engine.Permanent
		others     bool // the other players see the top card too
		cast       func(g *engine.Game, id model.ObjectID) error
	}{
		{name: "revealed", permanents: []engine.Permanent{{Card: "Garruk's Horde"}}, others: true, cast: cast},
		{name: "looked at", permanents: []engine.Permanent{{Card: "Augur of Autumn"}, {Card: "Hill Giant"}, {Card: "Birds of Paradise"}}, cast: cast},
		{name: "as listed", permanents: []engine.Permanent{{Card: "Garruk's Horde"}}, others: true, cast: func(g *engine.Game, id model.ObjectID) error {
			for _, a := range g.Actions(0) {
				if a.Kind == engine.ActionKindCast && a.Object == id {
					return g.Perform(0, a)
				}
			}
			return engine.ErrNoSuchAction
		}},
	}
	for _, tc := range tests {
		for _, waits := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, waiting %t", tc.name, waits), func(t *testing.T) {
				t.Parallel()

				asked := 0
				hidden := func(g *engine.Game) {
					asked++
					wantTopCards(t, g, g.ViewOf(0), 0, false)
					wantTopCards(t, g, g.ViewOf(1), 0, false)
				}
				var chooser engine.Chooser = picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
					if c.Purpose.Action == model.ActionPayMana {
						hidden(engine.Referee(v))
					}
					return nil
				}}
				if waits {
					chooser = engine.Declining{}
				}
				lands := len(tc.permanents)
				g := mustStartAt(t, engine.Config{Chooser: chooser}, topCardStart(append(slices.Clone(tc.permanents),
					engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Island"})...))
				for _, land := range g.Permanents(0)[lands:] {
					mustTapForMana(t, g, 0, land)
				}
				wantTopCards(t, g, g.ViewOf(0), 0, true)

				if err := tc.cast(g, g.Library(0)[1]); err != nil {
					t.Fatalf("casting the top card returned unexpected error: %v", err)
				}
				if waits {
					if _, ok := g.Question(); !ok {
						t.Fatal("the game waits for no choice, want the mana to pay")
					}
					hidden(g)
					hidden(g.Clone())
					mustChoose(t, g, 0)
				}

				if asked == 0 {
					t.Fatal("the mana was never chosen, want the top card looked at then")
				}
				if got := len(g.Library(0)); got != 1 {
					t.Fatalf("the library has %d cards, want 1", got)
				}
				wantTopCards(t, g, g.ViewOf(0), 0, true)
				wantTopCards(t, g, g.ViewOf(1), 0, tc.others)
			})
		}
	}
}

// TestRule401_5_TheNewTopCardIsHiddenWhileAnAbilityIsActivated checks that a card its cost puts on top of a library from a hand as an ability is activated is hidden from the other player
// for the rest of the activation (602.2b), and shown to them by Garruk's Horde once it is activated; its owner may know it, having put it there (401.4). One its cost puts there from the battlefield,
// as a mana ability's sacrifice does, is one the other player saw (400.2): they go on seeing it there. Cards that would go to a graveyard may go on top of the library instead.
func TestRule401_5_TheNewTopCardIsHiddenWhileAnAbilityIsActivated(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    engine.ActionKind
		ability model.Ability
		direct  func(g *engine.Game, id model.ObjectID) error // does it by the method given the choices, if something is asked still once the top card changed
		public  bool                                          // the card the cost puts on top comes from the battlefield, where the other player saw it
	}{
		{name: "activated", kind: engine.ActionKindActivate, ability: model.ActivatedAbility{
			Cost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}, SacrificeSelf: true}, Effect: model.Do(func(model.Ctx) {}), // asks of the permanent once the card discarded is on top
		}, direct: func(g *engine.Game, id model.ObjectID) error {
			return g.ActivateAbility(0, id, 0, engine.CastChoices{Paid: g.Hand(0)})
		}},
		{name: "mana", kind: engine.ActionKindMana, public: true, ability: model.ManaAbility{
			Cost: model.Cost{SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor, // asks the color once the permanent is on top
		}},
	}
	for _, tc := range tests {
		for _, listed := range []bool{true, false} {
			if !listed && tc.direct == nil {
				continue
			}
			t.Run(fmt.Sprintf("%s, listed %t", tc.name, listed), func(t *testing.T) {
				t.Parallel()

				recycler := model.Permanent(model.CopiableValues{Name: "Test Recycler", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{tc.ability}})
				putting := model.Permanent(model.CopiableValues{Name: "Test Putting On Top", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
					model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
						Text:    "If a card would be put into a graveyard, you may put it on top of its owner's library instead.",
						May:     model.ActionPutDiscardOnTop,
						Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
						Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
							m.To, m.Position = model.ZoneLibrary, model.LibraryPositionTop
							return m
						},
					}}}}},
				}})
				cards, asked := 2, 0
				var shown model.ObjectID
				chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
					if g := engine.Referee(v); len(g.Library(0)) > cards {
						asked++
						wantTopCards(t, g, g.ViewOf(1), 0, tc.public, shown)
					}
					return []int{0}
				}}
				s := topCardStart(engine.Permanent{Card: "Garruk's Horde"}, engine.Permanent{Card: "Test Putting On Top"}, engine.Permanent{Card: "Test Recycler"})
				s.Players[0].Hand = []string{"Hill Giant"}
				g := mustStartAt(t, engine.Config{Chooser: chooser, Catalog: mustCatalog(t, recycler, putting)}, s)
				shown = topCard(g) // the card Garruk's Horde shows until another is put on it, which its viewers then remember

				if id := g.Permanents(0)[2]; listed {
					mustPerform(t, g, mustListed(t, g, tc.kind, id))
				} else if err := tc.direct(g, id); err != nil {
					t.Fatalf("activating the ability of the permanent %d returned unexpected error: %v", id, err)
				}

				if asked == 0 {
					t.Fatal("nothing was asked once the top card changed, want the top card looked at then")
				}
				wantTopCards(t, g, g.ViewOf(1), 0, true, shown)
			})
		}
	}
}

// TestRule401_5_TheNewTopCardIsSeenOnceASpellCastWhileResolvingIsCast checks 401.5, 608.2g: the card under one cast as a spell resolves is seen by nobody as its mana is chosen,
// and by those Garruk's Horde shows it to at the resolving spell's next choice.
func TestRule401_5_TheNewTopCardIsSeenOnceASpellCastWhileResolvingIsCast(t *testing.T) {
	t.Parallel()

	var asked []model.Action
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if g := engine.Referee(v); len(g.Library(0)) == 1 {
			asked = append(asked, c.Purpose.Action)
			for viewer := range model.PlayerID(2) {
				wantTopCards(t, g, g.ViewOf(viewer), 0, c.Purpose.Action != model.ActionPayMana)
			}
		}
		if c.Purpose.Action == model.ActionCast {
			return []int{0}
		}
		return nil
	}}
	caster := instant("Test Caster", model.Do(func(ctx model.Ctx) {
		ctx.MayCastFor(ctx.LookAtTop(ctx.You(), 1)[0], model.CostFromAnotherEffect(func(model.Object) model.Cost { return model.Cost{Mana: model.ManaCost{Generic: 1}} }))
		ctx.May(ctx.You(), model.Purpose{Action: model.ActionDraw})
	}))
	s := topCardStart(engine.Permanent{Card: "Garruk's Horde"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Mountain"})
	s.Players[0].Hand = []string{"Test Caster"}
	g := mustStartAt(t, engine.Config{Chooser: chooser, Catalog: mustCatalog(t, caster)}, s)
	mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	for _, land := range g.Permanents(0)[1:] {
		mustTapForMana(t, g, 0, land)
	}
	passAll(t, g)

	if want := []model.Action{model.ActionPayMana, model.ActionDraw}; !slices.Equal(asked, want) {
		t.Errorf("asked for %v once the top card was cast, want %v", asked, want)
	}
}

// TestRule401_5_TheNewTopCardIsSeenAsWhatTriggeredOnTheCastIsPutOnTheStack checks 401.5, 601.2i, 603.3d: the card under the one cast is shown by Garruk's Horde
// as the ability that triggered on the cast is put on the stack, its target chosen: the spell has become cast.
func TestRule401_5_TheNewTopCardIsSeenAsWhatTriggeredOnTheCastIsPutOnTheStack(t *testing.T) {
	t.Parallel()

	watching := model.Permanent(model.CopiableValues{Name: "Test Watching", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})),
	}})
	asked := 0
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if g := engine.Referee(v); len(g.Library(0)) == 1 {
			asked++
			wantTopCards(t, g, g.ViewOf(0), 0, true)
			wantTopCards(t, g, g.ViewOf(1), 0, true)
		}
		return nil
	}}
	g := mustStartAt(t, engine.Config{Chooser: chooser, Catalog: mustCatalog(t, watching)},
		topCardStart(engine.Permanent{Card: "Garruk's Horde"}, engine.Permanent{Card: "Test Watching"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}))
	for _, land := range g.Permanents(0)[2:] {
		mustTapForMana(t, g, 0, land)
	}
	if err := g.CastSpell(0, g.Library(0)[1], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the top card) returned unexpected error: %v", err)
	}

	if asked == 0 {
		t.Fatal("no target was chosen, want the top card looked at then")
	}
}

// TestRule401_5_ARefusedCastHidesNoLaterTopCard checks 401.5, 601.2e: a cast that is refused is over, and Garruk's Horde shows the card on top once the one there is drawn.
func TestRule401_5_ARefusedCastHidesNoLaterTopCard(t *testing.T) {
	t.Parallel()

	s := topCardStart(engine.Permanent{Card: "Garruk's Horde"})
	s.Step = model.StepUpkeep
	g := mustStartAt(t, engine.Config{}, s)
	if err := g.CastSpell(0, g.Library(0)[1], engine.CastChoices{}); err == nil {
		t.Fatal("CastSpell(0, the top card) in the upkeep without mana returned no error, want it refused")
	}
	mustPassUntil(t, g, 3, model.StepDraw)

	wantTopCards(t, g, g.ViewOf(0), 0, true)
	wantTopCards(t, g, g.ViewOf(1), 0, true)
}

// topCardStart is a start of the main phase of player 0, of two players who each have a Forest under a Grizzly Bears in their library, with the permanents,
// which enter under player 0.
func topCardStart(permanents ...engine.Permanent) engine.Start {
	player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Grizzly Bears")}
	return engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{player, player}, Battlefield: permanents}
}

// TestRule400_2_AQuestionTellsItsChoiceToThePlayerAskedAlone checks 400.2: as player 1 chooses what they discard to Mind Rot, player 0 is told that they are asked, not the cards of their hand they are asked about.
func TestRule400_2_AQuestionTellsItsChoiceToThePlayerAskedAlone(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: engine.Declining{}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Forest", "Island", "Swamp"}}},
	})
	priority := engine.Question{Kind: engine.QuestionKindPriority}
	for p := range model.PlayerID(2) {
		if got, ok := g.ViewOf(p).Question(); !ok || !cmp.Equal(got, priority) {
			t.Errorf("Question() as player %d sees it before the spell = %+v, %t, want %+v", p, got, ok, priority)
		}
	}
	mustCastWith(t, g, 0, "Mind Rot", engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	passAll(t, g)

	asked, _ := g.Question()
	if asked.Player != 1 || len(asked.Choice.Options) != 3 {
		t.Fatalf("Question() = %+v, want player 1's choice among three cards", asked)
	}
	for p, want := range []engine.Question{{Kind: engine.QuestionKindChoice, Player: 1}, asked} {
		if got, ok := g.ViewOf(model.PlayerID(p)).Question(); !ok || !cmp.Equal(got, want) {
			t.Errorf("Question() as player %d sees it = %+v, %t, want %+v", p, got, ok, want)
		}
	}
}

// wantTopCards reports an error unless the view of the library of player p shows its top card as seen says, and of its other cards those remembered alone.
func wantTopCards(t *testing.T, g *engine.Game, v engine.PlayerView, p model.PlayerID, seen bool, remembered ...model.ObjectID) {
	t.Helper()

	library := g.Library(p)
	want := make([]model.ObjectID, len(library))
	for i, id := range library {
		if i == len(library)-1 && seen || slices.Contains(remembered, id) {
			want[i] = id
		}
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
		"ActivateAbility": act, "Choose": act, "CastSpell": act, "Concede": act, "DeclareAttackers": act, "DeclareBlockers": act,
		"PassPriority": act, "Perform": act, "PlayLand": act, "PlayLandAs": act, "TapForMana": act,
		"Clone": hidden, "Fingerprint": hidden,
		"SetChooser": driver, "IsOver": driver, "Winner": driver, "Fault": driver,
		"ViewOf":   "makes the view",
		"CardName": "names the card of any ID, seen or not: IDs follow the decks' order (400.2)",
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
	player := engine.PlayerStart{Life: 20, Hand: []string{"Dissenter's Deliverance", "Forest"}, Library: engine.NewLibrary("Forest", "Dissenter's Deliverance")}
	other := player
	other.Library = engine.NewLibrary("Forest", "Forest", "Dissenter's Deliverance")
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
