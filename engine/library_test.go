package engine_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const caster = model.PlayerID(1) // the player who casts, so that no test passes by acting on player 0

// libraryGame is a two-player game at the precombat main phase of player 1's first turn, where player 1 casts: their library holds the cards named, bottom first,
// player 0's holds Mountains, and the chooser makes the choices.
type libraryGame struct {
	*engine.Game

	opponent []model.ObjectID  // player 0's library as it starts
	asked    *[]choices.Choice // every choice the chooser is asked, the forced ones aside
}

// pickByAction has the chooser pick, for the actions given, the options its function returns, by index, and everything else as DefaultChooser does.
type pickByAction []struct {
	action model.Action
	pick   func(v engine.PlayerView, c choices.Choice) []int
}

func newLibraryGame(t *testing.T, picks pickByAction, library []string, cards ...*model.OracleCard) libraryGame {
	t.Helper()

	asked := new([]choices.Choice)
	cfg, decks := testConfig(t, cards...)
	cfg.Chooser = picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		*asked = append(*asked, c)
		for _, p := range picks {
			if p.action == c.Purpose.Action {
				return p.pick(v, c)
			}
		}
		return nil
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	for _, p := range []model.PlayerID{0, 1} {
		engine.EmptyLibrary(g, p)
	}
	engine.PutOnTopOfLibrary(g, 0, "Mountain", "Mountain", "Mountain")
	engine.PutOnTopOfLibrary(g, caster, library...)
	*asked = nil
	return libraryGame{Game: g, opponent: g.Library(0), asked: asked}
}

// cast has player 1 cast the card with the mana and resolve it.
func (g libraryGame) cast(t *testing.T, name string, mana ...model.Color) {
	t.Helper()

	mustCastWith(t, g.Game, caster, name, engine.CastChoices{}, mana...)
	passAll(t, g.Game)
}

// check says what the game has come to: player 1's library, bottom first, their hand without the Island they drew, and that player 0's library hasn't changed.
func (g libraryGame) check(t *testing.T, library, hand []string) {
	t.Helper()

	if got := names(g.Game, g.Library(caster)); !slices.Equal(got, library) {
		t.Errorf("player 1's library, bottom first = %q, want %q", got, library)
	}
	if got := names(g.Game, g.Hand(caster)); !slices.Equal(got, slices.Concat([]string{"Island"}, hand)) {
		t.Errorf("Hand(1) = %q, want an Island, the one drawn on turn 2, then %q", got, hand)
	}
	if got := g.Library(0); !slices.Equal(got, g.opponent) {
		t.Errorf("player 0's library = %v, want %v: it is not the one the spell is about", got, g.opponent)
	}
}

// checkAsked checks that every choice asked was player 1's, and was for the actions given, in order.
func (g libraryGame) checkAsked(t *testing.T, actions ...model.Action) {
	t.Helper()

	var got []model.Action
	for _, c := range *g.asked {
		if c.Player != caster {
			t.Errorf("a choice for %v was asked of player %d, want player 1", c.Purpose.Action, c.Player)
		}
		got = append(got, c.Purpose.Action)
	}
	if !slices.Equal(got, actions) {
		t.Errorf("the choices asked were for %v, want %v", got, actions)
	}
}

// firstAsked returns the first choice asked, which the test fails without.
func (g libraryGame) firstAsked(t *testing.T) choices.Choice {
	t.Helper()

	if len(*g.asked) == 0 {
		t.Fatal("no choice was asked, want at least one")
	}
	return (*g.asked)[0]
}

// byName returns the indexes of the options that are the cards named, in that order.
func byName(v engine.PlayerView, c choices.Choice, cards ...string) []int {
	chosen := []int{}
	for _, name := range cards {
		chosen = append(chosen, slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == name }))
	}
	return chosen
}

// picking returns what picks the cards named, in that order.
func picking(cards ...string) func(engine.PlayerView, choices.Choice) []int {
	return func(v engine.PlayerView, c choices.Choice) []int { return byName(v, c, cards...) }
}

func blue() []model.Color    { return []model.Color{model.ColorBlue} }
func twoBlue() []model.Color { return []model.Color{model.ColorBlue, model.ColorBlue} }

// scryTop is a library, bottom first, with Forest on top.
func scryTop() []string { return []string{"Plains", "Swamp", "Mountain", "Forest"} }

// TestRule701_22a_OptScriesOneThenDraws checks 701.22a, 608.2c: Opt has its caster look at the top card of their library and put it on the bottom or keep it on top, then draw a card:
// the one they bottomed isn't the one they draw.
func TestRule701_22a_OptScriesOneThenDraws(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		pick    []int
		library []string
		hand    []string
	}{
		{name: "bottom", pick: []int{0}, library: []string{"Forest", "Plains"}, hand: []string{"Swamp"}},
		{name: "keep", pick: []int{}, library: []string{"Plains", "Swamp"}, hand: []string{"Forest"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, pickByAction{{model.ActionScry, func(engine.PlayerView, choices.Choice) []int { return test.pick }}}, []string{"Plains", "Swamp", "Forest"})
			g.cast(t, "Opt", blue()...)

			g.check(t, test.library, test.hand)
			g.checkAsked(t, model.ActionScry)
			if c := g.firstAsked(t); len(c.Options) != 1 || g.Name(c.Options[0].Object) != "Forest" || c.Least != 0 || c.Most != 1 {
				t.Errorf("the scry choice = %+v, want any number of the one card on top, Forest", c)
			}
		})
	}
}

// TestRule701_22a_ScryPutsSomeOnTheBottomAndTheRestOnTopInTheOrderChosen checks 701.22a, 401.4: the cards put on the bottom, and those put on top, are each put in the order their player chooses,
// the first one above the other. Scry 4 of Forest, Mountain, Swamp, Plains puts Plains and Forest on the bottom, Plains above Forest, and Swamp on top of Mountain.
func TestRule701_22a_ScryPutsSomeOnTheBottomAndTheRestOnTopInTheOrderChosen(t *testing.T) {
	t.Parallel()

	scry4 := instant("Scry Four", model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 4) }))
	g := newLibraryGame(t, pickByAction{
		{model.ActionScry, picking("Forest", "Plains")},
		{model.ActionPutOnBottom, picking("Plains", "Forest")},
		{model.ActionPutOnTop, picking("Swamp", "Mountain")}}, []string{"Island", "Plains", "Swamp", "Mountain", "Forest"}, scry4)

	g.cast(t, "Scry Four")

	g.check(t, []string{"Forest", "Plains", "Island", "Mountain", "Swamp"}, nil)
	g.checkAsked(t, model.ActionScry, model.ActionPutOnBottom, model.ActionPutOnTop)
}

// TestRule701_22a_PreordainScriesTwoThenDraws checks 701.22a, 401.4, 608.2c: Preordain scries 2 then draws; cards bottomed are put in the order chosen, the first listed above the second.
func TestRule701_22a_PreordainScriesTwoThenDraws(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		picks   pickByAction
		library []string
		hand    []string
	}{
		{name: "one_on_the_bottom", picks: pickByAction{{model.ActionScry, picking("Forest")}}, library: []string{"Forest", "Plains", "Swamp"}, hand: []string{"Mountain"}},
		{
			name: "both_on_the_bottom_in_an_order", picks: pickByAction{{model.ActionScry, picking("Forest", "Mountain")}, {model.ActionPutOnBottom, picking("Mountain", "Forest")}},
			library: []string{"Forest", "Mountain", "Plains"}, hand: []string{"Swamp"},
		},
		{
			name: "none_on_the_bottom_in_an_order", picks: pickByAction{{model.ActionScry, picking()}, {model.ActionPutOnTop, picking("Mountain", "Forest")}},
			library: []string{"Plains", "Swamp", "Forest"}, hand: []string{"Mountain"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, test.picks, scryTop())
			g.cast(t, "Preordain", blue()...)

			g.check(t, test.library, test.hand)
		})
	}
}

// TestRule701_22a_SerumVisionsDrawsThenScriesTwo checks 701.22a, 608.2c: Serum Visions draws first, so it scries the two cards under the one it drew; Swamp is put on top of Mountain.
func TestRule701_22a_SerumVisionsDrawsThenScriesTwo(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{{model.ActionScry, picking()}, {model.ActionPutOnTop, picking("Swamp", "Mountain")}}, scryTop())

	g.cast(t, "Serum Visions", blue()...)

	g.check(t, []string{"Plains", "Mountain", "Swamp"}, []string{"Forest"})
	if c := g.firstAsked(t); len(c.Options) != 2 || g.Name(c.Options[0].Object) != "Mountain" || g.Name(c.Options[1].Object) != "Swamp" {
		t.Errorf("the scry choice = %+v, want Mountain, then Swamp, the two cards under the one drawn", c)
	}
}

// TestRule701_22b_ScryingZeroIsNoEventAndTheRestIsOne checks 701.22b, 701.22d, 701.25c, 701.25d: scry 0 and surveil 0 do nothing and trigger nothing; scrying or surveilling 1 or more triggers
// "whenever you scry" and "whenever you surveil", even from an empty library, where none of the actions can be done.
func TestRule701_22b_ScryingZeroIsNoEventAndTheRestIsOne(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher",
		model.Whenever(model.Scry(model.You()), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
		model.Whenever(model.Surveil(model.You()), model.Do(func(ctx model.Ctx) { ctx.GainLife(10, ctx.You()) })))
	for _, test := range []struct {
		name    string
		do      func(ctx model.Ctx)
		library []string
		life    int
		asked   []model.Action
	}{
		{name: "scry_0", do: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 0) }, library: scryTop(), life: 40},
		{name: "scry_negative", do: func(ctx model.Ctx) { ctx.Scry(ctx.You(), -2) }, library: scryTop(), life: 40},
		{name: "surveil_0", do: func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 0) }, library: scryTop(), life: 40},
		{name: "scry_1", do: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }, library: scryTop(), life: 41, asked: []model.Action{model.ActionScry}},
		{name: "surveil_1", do: func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 1) }, library: scryTop(), life: 50, asked: []model.Action{model.ActionSurveil}},
		{name: "scry_2_of_an_empty_library", do: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) }, life: 41},
		{name: "surveil_2_of_an_empty_library", do: func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 2) }, life: 50},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, nil, test.library, watcher, instant("Look", model.Do(test.do)))
			engine.PutOntoBattlefield(g.Game, caster, "Watcher")

			g.cast(t, "Look")
			passAll(t, g.Game) // the ability, if it triggered

			if got := g.Life(caster); got != test.life {
				t.Errorf("Life(1) = %d, want %d", got, test.life)
			}
			if got := names(g.Game, g.Library(caster)); !slices.Equal(got, test.library) {
				t.Errorf("player 1's library = %q, want it as it was, %q: nobody chose to move a card", got, test.library)
			}
			g.checkAsked(t, test.asked...)
		})
	}
}

// TestRule701_22a_ScryAndSurveilTriggerForThePlayersTheWordingSays checks 701.22d, 701.25d: "whenever you scry" and "whenever you surveil" trigger for the controller's own scry or surveil only,
// and "whenever an opponent scries" and "whenever an opponent surveils" for another player's only: player 1 scries and surveils, with a watcher under each player's control.
func TestRule701_22a_ScryAndSurveilTriggerForThePlayersTheWordingSays(t *testing.T) {
	t.Parallel()

	scry := func(who model.PlayerFilter) model.TriggerCondition[model.List[model.Scried]] { return model.Scry(who) }
	surveil := func(who model.PlayerFilter) model.TriggerCondition[model.List[model.Surveilled]] {
		return model.Surveil(who)
	}
	gainLife := model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	for _, test := range []struct {
		name    string
		look    func(ctx model.Ctx)
		watcher func(name string, who model.PlayerFilter) *model.OracleCard
	}{
		{"scry", func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }, func(name string, who model.PlayerFilter) *model.OracleCard {
			return testCreature(name, model.Whenever(scry(who), gainLife))
		}},
		{"surveil", func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 1) }, func(name string, who model.PlayerFilter) *model.OracleCard {
			return testCreature(name, model.Whenever(surveil(who), gainLife))
		}},
	} {
		for _, scope := range []struct {
			name string
			who  model.PlayerFilter
			you  bool
		}{{"you", model.You(), true}, {"an_opponent", model.AnOpponent(), false}} {
			for _, controller := range []model.PlayerID{0, caster} {
				t.Run(fmt.Sprintf("%s_%s_watcher_of_player_%d", test.name, scope.name, controller), func(t *testing.T) {
					t.Parallel()

					g := newLibraryGame(t, nil, scryTop(), test.watcher("Watcher", scope.who), instant("Look", model.Do(test.look)))
					engine.PutOntoBattlefield(g.Game, controller, "Watcher")
					before := g.Life(controller)

					g.cast(t, "Look")
					passAll(t, g.Game)

					want := before
					if (controller == caster) == scope.you {
						want++
					}
					if got := g.Life(controller); got != want {
						t.Errorf("Life(%d) = %d, want %d", controller, got, want)
					}
				})
			}
		}
	}
}

// TestRule701_22a_ScryOfFewerCardsThanNLooksAtWhatThereIs checks 701.22a, 608.2d: Preordain scrying 2 of a library of one card has its caster choose among that one card,
// which they put on the bottom, and so draw.
func TestRule701_22a_ScryOfFewerCardsThanNLooksAtWhatThereIs(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{{model.ActionScry, picking("Forest")}}, []string{"Forest"})

	g.cast(t, "Preordain", blue()...)

	g.check(t, nil, []string{"Forest"})
	if c := g.firstAsked(t); len(c.Options) != 1 {
		t.Errorf("len(Options) = %d, want 1: the only card of the library", len(c.Options))
	}
}

// TestRule701_25a_ConsiderSurveilsOneThenDraws checks 701.25a: Consider has its caster look at the top card of their library and put it into their graveyard or keep it on top, then draw a card.
func TestRule701_25a_ConsiderSurveilsOneThenDraws(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		pick      []int
		library   []string
		hand      []string
		graveyard []string
	}{
		{name: "graveyard", pick: []int{0}, library: []string{"Plains"}, hand: []string{"Swamp"}, graveyard: []string{"Forest"}},
		{name: "keep", pick: []int{}, library: []string{"Plains", "Swamp"}, hand: []string{"Forest"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, pickByAction{{model.ActionSurveil, func(engine.PlayerView, choices.Choice) []int { return test.pick }}}, []string{"Plains", "Swamp", "Forest"})
			g.cast(t, "Consider", blue()...)

			g.check(t, test.library, test.hand)
			g.checkAsked(t, model.ActionSurveil)
			if got := names(g.Game, g.Graveyard(caster)); !slices.Equal(got, slices.Concat(test.graveyard, []string{"Consider"})) {
				t.Errorf("Graveyard(1) = %q, want %q, then Consider", got, test.graveyard)
			}
			if got := g.Graveyard(0); len(got) != 0 {
				t.Errorf("Graveyard(0) = %v, want none", got)
			}
		})
	}
}

// TestRule701_25a_SurveilPutsSomeIntoTheGraveyardAndTheRestOnTopInTheOrderChosen checks 701.25a, 401.4: surveil 3 of Forest, Mountain, Swamp puts Forest into the graveyard,
// and the other two back on top, Swamp above Mountain as chosen.
func TestRule701_25a_SurveilPutsSomeIntoTheGraveyardAndTheRestOnTopInTheOrderChosen(t *testing.T) {
	t.Parallel()

	surveil3 := instant("Surveil Three", model.Do(func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 3) }))
	g := newLibraryGame(t, pickByAction{{model.ActionSurveil, picking("Forest")}, {model.ActionPutOnTop, picking("Swamp", "Mountain")}}, scryTop(), surveil3)

	g.cast(t, "Surveil Three")

	g.check(t, []string{"Plains", "Mountain", "Swamp"}, nil)
	g.checkAsked(t, model.ActionSurveil, model.ActionPutOnTop)
	if got := names(g.Game, g.Graveyard(caster)); !slices.Equal(got, []string{"Forest", "Surveil Three"}) {
		t.Errorf("Graveyard(1) = %q, want Forest, then Surveil Three", got)
	}
}

// TestRule401_4_PonderPutsTheTopThreeBackInTheOrderChosen checks 401.4, 701.24a, 608.2c: Ponder has its caster look at the top three cards of their library and put them back
// in the order they choose, then shuffle if they choose to, then draw: without shuffling, they draw the one they put on top, and the cards they put back are never moved.
func TestRule401_4_PonderPutsTheTopThreeBackInTheOrderChosen(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{
		{model.ActionPutOnTop, picking("Swamp", "Forest", "Mountain")},
		{model.ActionShuffle, func(engine.PlayerView, choices.Choice) []int { return []int{} }}}, scryTop())
	before := g.Library(caster) // Plains, Swamp, Mountain, Forest

	g.cast(t, "Ponder", blue()...)

	g.check(t, []string{"Plains", "Mountain", "Forest"}, []string{"Swamp"})
	g.checkAsked(t, model.ActionPutOnTop, model.ActionShuffle)
	if c := g.firstAsked(t); len(c.Options) != 3 || !c.Ordered {
		t.Errorf("the order choice = %+v, want an order of three cards", c)
	}
	if got := g.Library(caster); !slices.Equal(got, []model.ObjectID{before[0], before[2], before[3]}) {
		t.Errorf("player 1's library = %v, want %v: the cards put back stay the same objects", got, []model.ObjectID{before[0], before[2], before[3]})
	}
}

// TestRule701_24a_PonderShufflesIfItsCasterMay checks 701.24a: a caster who chooses to shuffle has the library randomized, so that what is left isn't as it was.
func TestRule701_24a_PonderShufflesIfItsCasterMay(t *testing.T) {
	t.Parallel()

	var library []string
	for range 6 {
		library = append(library, "Plains", "Island", "Swamp", "Mountain", "Forest")
	}
	g := newLibraryGame(t, pickByAction{{model.ActionShuffle, func(engine.PlayerView, choices.Choice) []int { return []int{0} }}}, library)
	before := g.Library(caster)

	g.cast(t, "Ponder", blue()...)

	g.checkAsked(t, model.ActionPutOnTop, model.ActionShuffle)
	after := g.Library(caster)
	if len(after) != len(before)-1 {
		t.Fatalf("len(Library(1)) = %d, want %d: one card is drawn", len(after), len(before)-1)
	}
	if slices.Equal(after, before[:len(before)-1]) {
		t.Error("player 1's library is as it was without the card drawn, want it shuffled")
	}
	if got := g.Library(0); !slices.Equal(got, g.opponent) {
		t.Errorf("player 0's library = %v, want %v: it is not shuffled", got, g.opponent)
	}
}

// TestRule701_34a_ExperimentalAuguryPutsOneIntoHandTheRestOnTheBottomInOrderThenProliferates checks 401.4, 608.2c, 701.34a:
// Experimental Augury has its caster look at the top three cards of their library, put one into their hand and the other two on the bottom in the order they choose,
// then proliferate.
func TestRule701_34a_ExperimentalAuguryPutsOneIntoHandTheRestOnTheBottomInOrderThenProliferates(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{
		{model.ActionPutIntoHand, picking("Mountain")},
		{model.ActionPutOnBottom, picking("Swamp", "Forest")}}, scryTop())
	bears := engine.PutOntoBattlefield(g.Game, caster, "Grizzly Bears")
	engine.PutCounters(g.Game, bears, model.CounterKindPlusOnePlusOne, 1)

	g.cast(t, "Experimental Augury", twoBlue()...)

	g.check(t, []string{"Forest", "Swamp", "Plains"}, []string{"Mountain"})
	g.checkAsked(t, model.ActionPutIntoHand, model.ActionPutOnBottom, model.ActionProliferate)
	if c := g.firstAsked(t); len(c.Options) != 3 || c.Least != 1 || c.Most != 1 {
		t.Errorf("the choice of the card for the hand = %+v, want one of the three cards", c)
	}
	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("+1/+1 counters on Grizzly Bears = %d, want 2: proliferated", got)
	}
}

// TestRule401_4_LookAtTheTopAndPutOneIntoHandPutsTheRestOnTheBottom checks 401.4, 608.2d: Impulse, Anticipate and Sleight of Hand look at the top four, three and two cards of their caster's library;
// the one they choose goes into their hand and the rest on the bottom, in the order chosen when there are several.
func TestRule401_4_LookAtTheTopAndPutOneIntoHandPutsTheRestOnTheBottom(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Plains", "Swamp", "Mountain", "Forest"} // Forest on top
	for _, test := range []struct {
		name    string
		mana    []model.Color
		picks   pickByAction
		library []string
		hand    []string
		options int
		asked   []model.Action
	}{
		{
			name: "Impulse", mana: twoBlue(), picks: pickByAction{{model.ActionPutIntoHand, picking("Swamp")}, {model.ActionPutOnBottom, picking("Mountain", "Plains", "Forest")}},
			library: []string{"Forest", "Plains", "Mountain", "Island"}, hand: []string{"Swamp"}, options: 4,
			asked: []model.Action{model.ActionPutIntoHand, model.ActionPutOnBottom},
		},
		{
			name: "Anticipate", mana: twoBlue(), picks: pickByAction{{model.ActionPutIntoHand, picking("Forest")}, {model.ActionPutOnBottom, picking("Swamp", "Mountain")}},
			library: []string{"Mountain", "Swamp", "Island", "Plains"}, hand: []string{"Forest"}, options: 3,
			asked: []model.Action{model.ActionPutIntoHand, model.ActionPutOnBottom},
		},
		{
			name: "Sleight of Hand", mana: blue(), picks: pickByAction{{model.ActionPutIntoHand, picking("Mountain")}},
			library: []string{"Forest", "Island", "Plains", "Swamp"}, hand: []string{"Mountain"}, options: 2,
			asked: []model.Action{model.ActionPutIntoHand}, // the other card goes on the bottom: there is no order to choose
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, test.picks, library)
			g.cast(t, test.name, test.mana...)

			g.check(t, test.library, test.hand)
			g.checkAsked(t, test.asked...)
			if c := g.firstAsked(t); len(c.Options) != test.options || g.Name(c.Options[0].Object) != "Forest" {
				t.Errorf("the first choice = %+v, want one of the top %d cards, the top one first", c, test.options)
			}
		})
	}
}

// TestLookAtTheTopOfAShortLibraryLooksAtWhatThereIs checks that Sleight of Hand looking at a library of one card puts it into the hand; of none, does nothing.
// No rule says it for "look at the top N cards" as it does for scry (701.22a): issue 32 decided it.
func TestLookAtTheTopOfAShortLibraryLooksAtWhatThereIs(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		library []string
		hand    []string
	}{
		{name: "one_card", library: []string{"Forest"}, hand: []string{"Forest"}},
		{name: "no_card"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, nil, test.library)
			g.cast(t, "Sleight of Hand", blue()...)

			g.check(t, nil, test.hand)
			if g.HasLost(caster) {
				t.Error("HasLost(1) = true, want false: no card is drawn")
			}
		})
	}
}

// TestRule401_4_BrainstormPutsTwoCardsFromHandOnTopInTheOrderChosen checks 401.4, 608.2c: Brainstorm has its caster draw three cards, then choose two cards from their hand
// and put them on top of their library in the order they choose, the first one on top.
func TestRule401_4_BrainstormPutsTwoCardsFromHandOnTopInTheOrderChosen(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{
		{model.ActionChooseToPutOnTop, picking("Forest", "Mountain")},
		{model.ActionPutOnTop, picking("Mountain", "Forest")}}, scryTop())

	g.cast(t, "Brainstorm", blue()...)

	g.check(t, []string{"Plains", "Forest", "Mountain"}, []string{"Swamp"})
	g.checkAsked(t, model.ActionChooseToPutOnTop, model.ActionPutOnTop)
	if c := g.firstAsked(t); len(c.Options) != 4 || c.Least != 2 || c.Most != 2 || c.Ordered {
		t.Errorf("the choice of the cards = %+v, want two of the four cards in hand", c)
	}
}

// TestLibraryChoicesAreWaitedForAndCloned checks that a game that waits for the choice of a scry, a surveil or the card to put into a hand, rather than have it made at once,
// comes to what making it at once does, and so does a clone made as it waits, given the same options; other options have it come to something else.
// Issue 53 decided that every choice of a resolution is waited for.
func TestLibraryChoicesAreWaitedForAndCloned(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		card   string
		action model.Action
		chosen string // what the options chosen are named
		other  []string
	}{
		{card: "Opt", action: model.ActionScry, chosen: "Forest"},
		{card: "Consider", action: model.ActionSurveil, chosen: "Forest"},
		{card: "Sleight of Hand", action: model.ActionPutIntoHand, chosen: "Forest", other: []string{"Mountain"}},
	} {
		t.Run(test.card, func(t *testing.T) {
			t.Parallel()

			atOnce := newLibraryGame(t, pickByAction{{test.action, picking(test.chosen)}}, scryTop())
			atOnce.cast(t, test.card, blue()...)

			cfg, decks := testConfig(t)
			cfg.Chooser = engine.Declining{}
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 2, model.StepPrecombatMain)
			engine.EmptyLibrary(g, 1)
			engine.EmptyLibrary(g, 0)
			engine.PutOnTopOfLibrary(g, 0, "Mountain", "Mountain", "Mountain")
			engine.PutOnTopOfLibrary(g, caster, scryTop()...)
			mustCastWith(t, g, caster, test.card, engine.CastChoices{}, model.ColorBlue)
			passAll(t, g)

			c, ok := engine.Waiting(g)
			if !ok || c.Player != caster || c.Purpose.Action != test.action {
				t.Fatalf("Waiting() = %+v, %t, want player 1's choice for %v", c, ok, test.action)
			}
			clone, other := g.Clone(), g.Clone()
			mustChoose(t, g, byName(g.ViewOf(c.Player), c, test.chosen)...)
			mustChoose(t, clone, byName(clone.ViewOf(c.Player), c, test.chosen)...)
			mustChoose(t, other, byName(other.ViewOf(c.Player), c, test.other...)...)

			if got, want := summary(g), summary(atOnce.Game); got != want {
				t.Errorf("game that waited came to\n%s, want\n%s, as when the choice is made at once", got, want)
			}
			if got, want := summary(clone), summary(g); got != want {
				t.Errorf("clone came to\n%s, want\n%s", got, want)
			}
			if got, notWant := summary(other), summary(g); got == notWant {
				t.Errorf("clone given other options came to the same:\n%s", got)
			}
		})
	}
}

// TestRule614_1c_CastleVantressEntersTappedUnlessItsPlayerControlsAnIsland checks 614.1c, 110.5b: Castle Vantress enters tapped unless its controller controls an Island:
// an Island of another player doesn't count.
func TestRule614_1c_CastleVantressEntersTappedUnlessItsPlayerControlsAnIsland(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		island model.PlayerID
		none   bool
		tapped bool
	}{
		{name: "an_island_it_controls", island: caster, tapped: false},
		{name: "an_island_another_player_controls", island: 0, tapped: true},
		{name: "no_island", none: true, tapped: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, nil, scryTop())
			if !test.none {
				engine.PutOntoBattlefield(g.Game, test.island, "Island")
			}
			castle, err := g.PlayLand(caster, engine.PutInHand(g.Game, caster, "Castle Vantress")[0])
			if err != nil {
				t.Fatalf("PlayLand(1, Castle Vantress) returned unexpected error: %v", err)
			}

			if tapped, _ := g.IsTapped(castle); tapped != test.tapped {
				t.Errorf("IsTapped(Castle Vantress) = %t, want %t", tapped, test.tapped)
			}
		})
	}
}

// TestRule605_1a_CastleVantressTapsForBlue checks 605.1a: Castle Vantress taps for {U}.
func TestRule605_1a_CastleVantressTapsForBlue(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, nil, scryTop())
	castle := engine.PutOntoBattlefield(g.Game, caster, "Castle Vantress")

	if err := g.TapForMana(caster, castle, engine.ManaChoice{Ability: 1}); err != nil { // index 1: "This land enters tapped unless ..." is the first, as printed (113.2c)
		t.Fatalf("TapForMana(1, Castle Vantress) returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(caster, model.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(1, %v) = %d, want 1", model.ColorBlue, got)
	}
}

// TestRule701_22a_CastleVantressScriesTwoForItsAbility checks 602.2, 701.22a: for {2}{U}{U} and tapping it, Castle Vantress has its controller scry 2,
// which they do before anything is drawn.
func TestRule701_22a_CastleVantressScriesTwoForItsAbility(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{{model.ActionScry, picking("Forest")}}, scryTop())
	castle := engine.PutOntoBattlefield(g.Game, caster, "Castle Vantress")

	for _, c := range []model.Color{model.ColorColorless, model.ColorColorless, model.ColorBlue, model.ColorBlue} {
		engine.AddMana(g.Game, caster, c)
	}
	if err := g.ActivateAbility(caster, castle, 2, engine.CastChoices{}); err != nil { // index 2: its "enters tapped" and its mana ability come first, as printed (113.2c)
		t.Fatalf("ActivateAbility(1, Castle Vantress, 2) returned unexpected error: %v", err)
	}
	passAll(t, g.Game)

	g.checkAsked(t, model.ActionScry)
	if c := g.firstAsked(t); len(c.Options) != 2 {
		t.Errorf("len(Options) = %d, want 2: Castle Vantress scries 2", len(c.Options))
	}
	if got, want := names(g.Game, g.Library(caster)), []string{"Forest", "Plains", "Swamp", "Mountain"}; !slices.Equal(got, want) {
		t.Errorf("player 1's library, bottom first = %q, want %q: Forest, put on the bottom, and the others in the order they were", got, want)
	}
	if got := g.Library(0); !slices.Equal(got, g.opponent) {
		t.Errorf("player 0's library = %v, want %v", got, g.opponent)
	}
}

// TestRule701_23b_ASearchForACardWithAStatedQualityMayFindNone checks 701.23b: a player searching for a card with a stated quality, as Nature's Lore has them search for a Forest,
// finds one at most, and may find none though their library holds some.
func TestRule701_23b_ASearchForACardWithAStatedQualityMayFindNone(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionSearch {
			asked = append(asked, c)
			return []int{}
		}
		return nil
	}})
	engine.PutOnTopOfLibrary(g, 0, "Forest", "Forest")

	mustCastWithManaInPool(t, g, 0, "Nature's Lore", model.ColorGreen, model.ColorGreen)
	passAll(t, g)

	if len(asked) != 1 || len(asked[0].Options) < 2 || asked[0].Least != 0 || asked[0].Most != 1 {
		t.Errorf("choices of the search = %+v, want one, of none or one of the Forests", asked)
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none: nothing was found", got)
	}
}

// TestRule701_24a_PathToExileShufflesTheLibraryOfThePlayerWhoSearched checks 701.24a: the controller of the creature Path to Exile exiles searches their library
// and shuffles it, and its caster's library stays in order.
func TestRule701_24a_PathToExileShufflesTheLibraryOfThePlayerWhoSearched(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	casters, searched := g.Library(0), g.Library(1)

	mustCastWith(t, g, 0, "Path to Exile", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorWhite)
	passAll(t, g)

	if got := g.Library(0); !slices.Equal(got, casters) {
		t.Errorf("Library(0) = %v, want %v: its owner searched nothing", got, casters)
	}
	after := g.Library(1)
	kept := slices.DeleteFunc(slices.Clone(searched), func(id model.ObjectID) bool { return !slices.Contains(after, id) })
	if slices.Equal(after, kept) {
		t.Errorf("Library(1) = %v, want it shuffled", after)
	}
}
