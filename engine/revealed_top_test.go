package engine_test

// A card an effect has a player play with revealed on top of their library becomes a new object once it has stopped being revealed and is revealed again (401.6).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule401_6_ARevealedCardRevealedAgainIsANewObject checks that the top card Garruk's Horde reveals is a new object once the Horde has left the battlefield,
// for no longer than it takes to return, and reveals it again (401.6).
func TestRule401_6_ARevealedCardRevealedAgainIsANewObject(t *testing.T) {
	t.Parallel()

	g := startRevealing(t, []string{"Garruk's Horde"}, flickerFirstPermanent)
	top := topCard(g)
	castKnowing(t, g, 0)

	wantNewTopCard(t, g, top, "Grizzly Bears")
}

// TestRule401_6_ACardCoveredThenUncoveredIsANewObject checks that the card Garruk's Horde reveals is a new object once a card has been put on it, and it is the top card again (401.6).
func TestRule401_6_ACardCoveredThenUncoveredIsANewObject(t *testing.T) {
	t.Parallel()

	g := startRevealing(t, []string{"Garruk's Horde", "Island"}, func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, ctx.Permanents(model.ObjectFilter{})[1])
		ctx.Draw(1, ctx.You())
	})
	top := topCard(g)
	castKnowing(t, g, 0)

	wantNewTopCard(t, g, top, "Grizzly Bears")
}

// TestRule701_20d_ARevealedCardAShuffleLeavesOnTopIsANewObject checks that the revealed card of a library of one card is a new object once that library is shuffled (701.20d).
func TestRule701_20d_ARevealedCardAShuffleLeavesOnTopIsANewObject(t *testing.T) {
	t.Parallel()

	g := startRevealing(t, []string{"Garruk's Horde"}, func(ctx model.Ctx) {
		ctx.Draw(2, ctx.You())
		ctx.Shuffle(ctx.You())
	})
	bottom := g.Library(0)[0]
	castKnowing(t, g, 0)

	wantNewTopCard(t, g, bottom, "Forest")
}

// TestRule701_20d_AnEffectFollowsTheRevealedCardThroughItsOwnShuffle checks that a spell that shuffles a library goes on acting on the revealed card it had found there,
// which becomes a new object as it is revealed again, if it still is in the library by then (701.20d).
func TestRule701_20d_AnEffectFollowsTheRevealedCardThroughItsOwnShuffle(t *testing.T) {
	t.Parallel()

	g := startRevealing(t, []string{"Garruk's Horde"}, func(ctx model.Ctx) {
		ctx.Draw(2, ctx.You())
		found := ctx.LookAtTop(ctx.You(), 1)
		ctx.Shuffle(ctx.You())
		ctx.PutIntoHand(found...)
	})
	castKnowing(t, g, 0)

	if library := g.Library(0); len(library) != 0 {
		t.Errorf("Library(0) = %v, want it empty, the card found put into the hand", library)
	}
}

// TestRule701_20d_ARevealedCardPutBackOnTopIsANewObject checks that the revealed top card is a new object once it has been reordered under another card and back within one effect,
// with nothing happening in between (701.20d).
func TestRule701_20d_ARevealedCardPutBackOnTopIsANewObject(t *testing.T) {
	t.Parallel()

	reversing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Ordered {
			return []int{1, 0}
		}
		return nil
	}}
	twice := instant("Test Reorder Twice", model.Do(func(ctx model.Ctx) {
		ctx.PutBackInAnyOrder(ctx.You(), 2)
		ctx.PutBackInAnyOrder(ctx.You(), 2)
	}))
	s := topCardStart(engine.Permanent{Card: "Garruk's Horde"})
	g := mustStartAt(t, engine.Config{Chooser: reversing, Catalog: mustCatalog(t, twice)}, s)
	top := topCard(g)
	mustCastWith(t, g, 0, "Test Reorder Twice", engine.CastChoices{})
	passAll(t, g)

	wantNewTopCard(t, g, top, "Grizzly Bears")
}

// TestRule701_20d_ARevealedCardADiscardArrangedOnTopIsANewObjectOnceShuffled checks that the card Library of Leng has its controller arrange on top of their library is revealed
// there, so that a shuffle that leaves it on top, later in the same effect, makes it a new object (701.20d).
func TestRule701_20d_ARevealedCardADiscardArrangedOnTopIsANewObjectOnceShuffled(t *testing.T) {
	t.Parallel()

	reversing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Ordered {
			return []int{1, 0}
		}
		return nil
	}}
	var arranged model.Object
	discarder := instant("Test Discard and Shuffle", model.Do(func(ctx model.Ctx) {
		ctx.Discard(model.Discarding{Hand: true}, ctx.You())
		arranged = ctx.Object(ctx.LookAtTop(ctx.You(), 1)[0])
		ctx.Shuffle(ctx.You())
	}))
	s := topCardStart(engine.Permanent{Card: "Garruk's Horde"}, engine.Permanent{Card: "Library of Leng"})
	s.Players[0].Library = engine.Library{}
	s.Players[0].Hand = []string{"Forest", "Grizzly Bears"}
	g := mustStartAt(t, engine.Config{Chooser: reversing, Seed: 2, Catalog: mustCatalog(t, discarder)}, s)
	mustCastWith(t, g, 0, "Test Discard and Shuffle", engine.CastChoices{})
	passAll(t, g)

	top, _ := g.Object(topCard(g))
	if top.Name != arranged.Name {
		t.Fatalf("the shuffle left %q on top, want %q, the card arranged there", top.Name, arranged.Name)
	}
	wantNewTopCard(t, g, arranged.ID, arranged.Name)
}

// TestRule401_6_ACardRevealedAsAnActEndsIsFollowed checks that the card under one cast from the top of a library while a spell resolves is revealed once the cast is done (601.2i),
// so that the shuffle the spell goes on with makes it a new object (701.20d).
func TestRule401_6_ACardRevealedAsAnActEndsIsFollowed(t *testing.T) {
	t.Parallel()

	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCast {
			return []int{0}
		}
		return nil
	}}
	caster := instant("Test Caster", model.Do(func(ctx model.Ctx) {
		ctx.MayCastWithoutPaying(ctx.LookAtTop(ctx.You(), 1)[0], model.AtLeast(0))
		ctx.Shuffle(ctx.You())
	}))
	s := topCardStart(engine.Permanent{Card: "Garruk's Horde"})
	g := mustStartAt(t, engine.Config{Chooser: chooser, Catalog: mustCatalog(t, caster)}, s)
	under := g.Library(0)[0]
	mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	passAll(t, g)

	wantNewTopCard(t, g, under, "Forest")
}

// TestRule401_6_TheNewObjectIsKnownAsTheCardWas checks that the players who knew the card a revealed card was, shown it on top, know the new object it becomes, which stays in its place (401.5).
func TestRule401_6_TheNewObjectIsKnownAsTheCardWas(t *testing.T) {
	t.Parallel()

	g := startRevealing(t, []string{"Garruk's Horde"},
		flickerFirstPermanent,
		func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(model.ObjectFilter{})[0]) })
	top := topCard(g)
	castKnowing(t, g, 0)
	castKnowing(t, g, 1)

	wantNewTopCard(t, g, top, "Grizzly Bears")
	wantSeen(t, g, []model.ObjectID{topCard(g)}, [][]string{{"Grizzly Bears"}, {"Grizzly Bears"}})
}

// TestRule401_6_ACardNotRevealedAgainIsTheSameObject checks that a card stays the same object once it has stopped being revealed, as long as it isn't revealed again,
// and one its owner may only look at stays it whatever it does.
func TestRule401_6_ACardNotRevealedAgainIsTheSameObject(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		permanent string
		effect    func(model.Ctx)
	}{
		"the_horde_is_destroyed":  {permanent: "Garruk's Horde", effect: func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(model.ObjectFilter{})[0]) }},
		"looked_at_with_no_horde": {permanent: "Augur of Autumn", effect: flickerFirstPermanent},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startRevealing(t, []string{tc.permanent}, tc.effect)
			top := topCard(g)
			castKnowing(t, g, 0)

			if got := topCard(g); got != top {
				t.Errorf("the top card is object %d, want %d still", got, top)
			}
		})
	}
}

// TestRule401_6_AnEffectKeepsTheCardRevealedAgainBetweenItsInstructions checks that a card covered and then revealed again as one instruction of an effect takes the card above it
// is still the one the next instruction of that effect moves, having looked at it.
func TestRule401_6_AnEffectKeepsTheCardRevealedAgainBetweenItsInstructions(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		rest  func(model.Ctx, model.ObjectID)
		moved func(*engine.Game) model.ObjectID
	}{
		"to_the_bottom": {
			rest: func(ctx model.Ctx, id model.ObjectID) {
				ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, id)
			},
			moved: func(g *engine.Game) model.ObjectID { return g.Library(0)[0] },
		},
		"to_the_graveyard": {
			rest:  func(ctx model.Ctx, id model.ObjectID) { ctx.PutIntoGraveyard(id) },
			moved: func(g *engine.Game) model.ObjectID { return g.Graveyard(0)[1] }, // after the first spell
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startRevealing(t, []string{"Garruk's Horde", "Island"},
				func(ctx model.Ctx) {
					ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, ctx.Permanents(model.ObjectFilter{})[1])
				},
				func(ctx model.Ctx) {
					top := ctx.LookAtTop(ctx.You(), 2)
					ctx.PutIntoHand(top[0])
					tc.rest(ctx, top[1])
				})
			castKnowing(t, g, 0)
			castKnowing(t, g, 1)

			if o, _ := g.Object(tc.moved(g)); o.Name != "Grizzly Bears" {
				t.Errorf("the effect moved %q, want Grizzly Bears, library %v, graveyard %v", o.Name, g.Library(0), g.Graveyard(0))
			}
		})
	}
}

// flickerFirstPermanent exiles the first permanent on the battlefield, then returns it.
func flickerFirstPermanent(ctx model.Ctx) {
	for _, left := range ctx.Exile(ctx.Permanents(model.ObjectFilter{})[0]) {
		ctx.PutOntoBattlefield(model.Entering{}, left.Became)
	}
}

// startRevealing is [startKnowing] with player 0 controlling the permanents.
func startRevealing(t *testing.T, permanents []string, effects ...func(model.Ctx)) *engine.Game {
	t.Helper()

	own := make([]*model.OracleCard, len(effects))
	for i, effect := range effects {
		own[i] = instant(knowingSpell(i), model.Do(effect))
	}
	player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Hill Giant", "Grizzly Bears")}
	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{player, player}}
	for _, name := range permanents {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, own...)}, s)
}

// topCard returns the card on top of player 0's library.
func topCard(g *engine.Game) model.ObjectID {
	library := g.Library(0)
	return library[len(library)-1]
}

// wantNewTopCard reports an error unless player 0's top card is the named card and another object than was.
func wantNewTopCard(t *testing.T, g *engine.Game, was model.ObjectID, name string) {
	t.Helper()

	got := topCard(g)
	if o, _ := g.Object(got); got == was || o.Name != name {
		t.Errorf("the top card is object %d, %q, want %q as another object than %d", got, o.Name, name, was)
	}
}
