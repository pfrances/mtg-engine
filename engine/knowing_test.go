package engine_test

// Which cards of the hidden zones the players know (400.2): those they looked at (701.20e) or were shown (701.20a), for as long as they can follow them.

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_20e_OnlyThePlayerWhoLooksSeesTheCards checks that the player whose spell has them look at the top cards of their library goes on seeing those they left there,
// and that neither of the two others does (701.20e, 701.22a, 701.25a, 401.4).
func TestRule701_20e_OnlyThePlayerWhoLooksSeesTheCards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		looks func(model.Ctx)
	}{
		{name: "look", looks: func(ctx model.Ctx) { ctx.LookAtTop(ctx.You(), 2) }},
		{name: "scry", looks: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) }},
		{name: "surveil", looks: func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 2) }},
		{name: "put_back_in_any_order", looks: func(ctx model.Ctx) { ctx.PutBackInAnyOrder(ctx.You(), 2) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := startKnowing(t, tc.looks)
			castKnowing(t, g, 0)

			wantSeen(t, g, g.Library(0), [][]string{{"", "Hill Giant", "Grizzly Bears"}, {"", "", ""}, {"", "", ""}})
			wantSeen(t, g, g.Library(1), [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}})
		})
	}
}

// TestRule701_24a_AShuffleMakesThePlayersForgetTheLibrary checks that once their library is shuffled, the player who looked at its cards knows none of it (701.24a),
// and that shuffling another's makes them forget nothing.
func TestRule701_24a_AShuffleMakesThePlayersForgetTheLibrary(t *testing.T) {
	t.Parallel()

	g := startKnowing(t, func(ctx model.Ctx) { ctx.LookAtTop(ctx.You(), 2) }, func(ctx model.Ctx) { ctx.Shuffle(1) }, func(ctx model.Ctx) { ctx.Shuffle(0) })
	castKnowing(t, g, 0)
	castKnowing(t, g, 1)
	wantSeen(t, g, g.Library(0), [][]string{{"", "Hill Giant", "Grizzly Bears"}, {"", "", ""}, {"", "", ""}})

	castKnowing(t, g, 2)
	wantSeen(t, g, g.Library(0), [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}})
}

// TestRule701_20a_EveryPlayerSeesTheRevealedCards checks that every player goes on seeing the cards a spell reveals where they stay (701.20b), and no other card:
// the top card of its caster's library, and one in another player's hand.
func TestRule701_20a_EveryPlayerSeesTheRevealedCards(t *testing.T) {
	t.Parallel()

	g := startKnowing(t, func(ctx model.Ctx) {
		ctx.Reveal(ctx.LookAtTop(ctx.You(), 1)...)
		ctx.Reveal(ctx.Hand(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})...)
	})
	held := engine.PutInHand(g, 1, "Island", "Typhoid Rats")
	castKnowing(t, g, 0)

	wantSeen(t, g, g.Library(0), [][]string{{"", "", "Grizzly Bears"}, {"", "", "Grizzly Bears"}, {"", "", "Grizzly Bears"}})
	wantSeen(t, g, held, [][]string{{"Island", ""}, {"Island", "Typhoid Rats"}, {"Island", ""}})
}

// TestRule400_7_ThePlayersFollowACardTheyKnowFromTheLibraryToTheHand checks that as its owner draws the top card of their library, a player who knew it knows the card of the hand it becomes,
// though it is a new object (400.7), and one who didn't sees only that the hand has one more (402.3).
func TestRule400_7_ThePlayersFollowACardTheyKnowFromTheLibraryToTheHand(t *testing.T) {
	t.Parallel()

	const reveal, look, draw = 0, 1, 2
	for name, tc := range map[string]struct {
		first   int
		another string // what another player sees in the hand
	}{
		"revealed":  {first: reveal, another: "Grizzly Bears"},
		"looked_at": {first: look, another: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startKnowing(t,
				func(ctx model.Ctx) { ctx.Reveal(ctx.LookAtTop(ctx.You(), 1)...) },
				func(ctx model.Ctx) { ctx.LookAtTop(ctx.You(), 1) },
				func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })
			castKnowing(t, g, tc.first)
			castKnowing(t, g, draw)

			wantSeen(t, g, g.Hand(0), [][]string{{"Grizzly Bears"}, {tc.another}, {tc.another}})
		})
	}
}

// TestRule401_4_ThePlayersForgetWhatMovesOutOfTheirSight checks that what every player knew is forgotten by those who can't tell anymore which card it is:
// where their owner may have put them in another order, or one of them in a library, which they don't reveal (401.4). The owner, who put it there, knows it still.
func TestRule401_4_ThePlayersForgetWhatMovesOutOfTheirSight(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		then        func(model.Ctx)
		own, others []string // the library of player 0, then their hand of an Island and Typhoid Rats, as they see it and as the others do
	}{
		{name: "nothing", then: func(model.Ctx) {},
			own: []string{"", "Hill Giant", "Grizzly Bears", "Island", "Typhoid Rats"}, others: []string{"", "Hill Giant", "Grizzly Bears", "Island", "Typhoid Rats"}},
		{name: "look_at_one", then: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) },
			own: []string{"", "Hill Giant", "Grizzly Bears", "Island", "Typhoid Rats"}, others: []string{"", "Hill Giant", "Grizzly Bears", "Island", "Typhoid Rats"}},
		{name: "look_at_two", then: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) },
			own: []string{"", "Hill Giant", "Grizzly Bears", "Island", "Typhoid Rats"}, others: []string{"", "", "", "Island", "Typhoid Rats"}},
		{name: "library_to_the_bottom", then: func(ctx model.Ctx) {
			ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, ctx.LookAtTop(ctx.You(), 1)...)
		}, own: []string{"Grizzly Bears", "", "Hill Giant", "Island", "Typhoid Rats"}, others: []string{"", "", "Hill Giant", "Island", "Typhoid Rats"}},
		{name: "hand_to_the_library", then: func(ctx model.Ctx) {
			ctx.PutIntoLibrary(model.LibraryPlacement{}, ctx.Hand(ctx.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})...)
		}, own: []string{"", "Hill Giant", "Grizzly Bears", "Island", "Typhoid Rats"}, others: []string{"", "Hill Giant", "Grizzly Bears", "", ""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := startKnowing(t, func(ctx model.Ctx) {
				ctx.Reveal(ctx.LookAtTop(ctx.You(), 2)...)
				ctx.Reveal(ctx.Hand(ctx.You(), model.ObjectFilter{})...)
			}, tc.then)
			engine.PutInHand(g, 0, "Island", "Typhoid Rats")
			castKnowing(t, g, 0)
			castKnowing(t, g, 1)

			wantSeen(t, g, append(g.Library(0), g.Hand(0)...), [][]string{tc.own, tc.others, tc.others})
		})
	}
}

// TestRule401_4_OnlyWhoPutsCardsOnTheBottomInOrderKnowsThem checks that a player who scries both cards to the bottom knows them there, in the order they put them,
// while nobody knows those a text puts there in a random order.
func TestRule401_4_OnlyWhoPutsCardsOnTheBottomInOrderKnowsThem(t *testing.T) {
	t.Parallel()

	bothToTheBottom := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionScry {
			return []int{0, 1}
		}
		return nil
	}}
	for name, tc := range map[string]struct {
		puts func(model.Ctx)
		own  []string
	}{
		"chosen_order": {puts: func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) }, own: []string{"Hill Giant", "Grizzly Bears", ""}},
		"random_order": {puts: func(ctx model.Ctx) {
			ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom, RandomOrder: true}, ctx.LookAtTop(ctx.You(), 2)...)
		}, own: []string{"", "", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startKnowingWith(t, bothToTheBottom, tc.puts)
			castKnowing(t, g, 0)

			wantSeen(t, g, g.Library(0), [][]string{tc.own, {"", "", ""}, {"", "", ""}})
		})
	}
}

// TestRule401_5_ACardAnEffectShowedOnTopIsKnownInTheHand checks that the players who see the top card of a library with Garruk's Horde know it once it is in its owner's hand (400.7),
// and that of two cards put there at once they know the one that was on top alone.
func TestRule401_5_ACardAnEffectShowedOnTopIsKnownInTheHand(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		takes       func(ctx model.Ctx, top []model.ObjectID)
		own, others []string
	}{
		"drawn": {takes: func(ctx model.Ctx, _ []model.ObjectID) { ctx.Draw(1, ctx.You()) }, own: []string{"Grizzly Bears"}, others: []string{"Grizzly Bears"}},
		"two_at_once": {
			takes: func(ctx model.Ctx, top []model.ObjectID) { ctx.PutIntoHand(top...) },
			own:   []string{"Grizzly Bears", "Hill Giant"}, others: []string{"Grizzly Bears", ""},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var top []model.ObjectID
			g := startKnowing(t, func(ctx model.Ctx) { tc.takes(ctx, top) })
			top = []model.ObjectID{g.Library(0)[2], g.Library(0)[1]}
			engine.PutOntoBattlefield(g, 0, "Garruk's Horde")
			castKnowing(t, g, 0)

			wantSeen(t, g, g.Hand(0), [][]string{tc.own, tc.others, tc.others})
		})
	}
}

// TestRule400_2_ACardLeavingAHandHidesWhichOfItsTwinsIsLeft checks that a player who knows one of two Forests of a hand doesn't know, as the other is put onto the battlefield,
// that a Forest is left: they can't tell which one it was. One who knew the Forest put there knows the other cards still, and so do they all where the cards have other names.
func TestRule400_2_ACardLeavingAHandHidesWhichOfItsTwinsIsLeft(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		unknown, known []string // the cards of the hand of player 0, by what every player was shown
		others         []string // the hand as the others see it, once its first card has left it
	}{
		"unknown_twin_leaves": {unknown: []string{"Forest"}, known: []string{"Forest", "Island"}, others: []string{"", "Island"}},
		"known_twin_leaves":   {known: []string{"Forest", "Forest", "Island"}, others: []string{"Forest", "Island"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var shown []model.ObjectID
			g := startKnowing(t, func(ctx model.Ctx) { ctx.Reveal(shown...) },
				func(ctx model.Ctx) {
					ctx.PutOntoBattlefield(model.Entering{}, ctx.Hand(ctx.You(), model.ObjectFilter{})[0])
				})
			engine.PutInHand(g, 0, tc.unknown...)
			shown = engine.PutInHand(g, 0, tc.known...)
			castKnowing(t, g, 0)
			castKnowing(t, g, 1)

			wantSeen(t, g, g.Hand(0), [][]string{{tc.known[len(tc.known)-2], "Island"}, tc.others, tc.others})
		})
	}
}

// TestRule701_44a_EveryPlayerSeesTheCardAnExploringPermanentReveals checks that every player sees the card explored (701.44a), where a nonland card stays and in the hand a land is put into,
// a player who doesn't explore included.
func TestRule701_44a_EveryPlayerSeesTheCardAnExploringPermanentReveals(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		lands         []string // put on top of the library
		library, hand []string // as every player sees them, the caster's own hand aside
	}{
		"nonland": {library: []string{"", "", "Grizzly Bears"}, hand: []string{}},
		"land":    {lands: []string{"Island"}, library: []string{"", "", ""}, hand: []string{"Island"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var bears model.ObjectID
			g := startKnowing(t, func(ctx model.Ctx) { ctx.Explore(bears) })
			bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.PutOnTopOfLibrary(g, 0, tc.lands...)
			castKnowing(t, g, 0)

			wantSeen(t, g, g.Library(0), [][]string{tc.library, tc.library, tc.library})
			wantSeen(t, g, g.Hand(0), [][]string{tc.hand, tc.hand, tc.hand})
		})
	}
}

// TestRule701_20a_EveryPlayerSeesTheCardFoundRevealingFromTheTop checks that a player who reveals cards from the top of their library until they reveal a land shows it to every player, who know it in the hand,
// and that none knows where the others went, on the bottom in a random order.
func TestRule701_20a_EveryPlayerSeesTheCardFoundRevealingFromTheTop(t *testing.T) {
	t.Parallel()

	g := startKnowing(t, func(ctx model.Ctx) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDraw]{
			Text:    "If a player would draw a card, they reveal cards from the top of their library until they reveal a land card instead.",
			Applies: func(model.View, model.ProposedDraw) bool { return true },
			Modify: func(_ model.Replacing, e model.ProposedDraw) model.ProposedDraw {
				e.Instead = &model.RevealUntil{Card: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}}
				return e
			},
		}}}})
		ctx.Draw(1, ctx.You())
	})
	castKnowing(t, g, 0)

	wantSeen(t, g, g.Hand(0), [][]string{{"Forest"}, {"Forest"}, {"Forest"}})
	wantSeen(t, g, g.Library(0), [][]string{{"", ""}, {"", ""}, {"", ""}})
}

// TestRule701_20a_EveryPlayerSeesTheCardRevealedForALand checks that a player who reveals a card of their hand as Port Town enters shows it to every player,
// though it stays in their hand (701.20b), and one who doesn't shows none.
func TestRule701_20a_EveryPlayerSeesTheCardRevealedForALand(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		reveals bool
		others  []string
	}{
		"revealed": {reveals: true, others: []string{"", "Island"}},
		"declined": {others: []string{"", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startKnowingWith(t, revealing(tc.reveals, new([]choices.Choice)))
			land := engine.PutInHand(g, 0, "Port Town")[0]
			engine.PutInHand(g, 0, "Hill Giant", "Island")
			if _, err := g.PlayLand(0, land); err != nil {
				t.Fatalf("PlayLand(Port Town) returned unexpected error: %v", err)
			}

			wantSeen(t, g, g.Hand(0), [][]string{{"Hill Giant", "Island"}, tc.others, tc.others})
		})
	}
}

// TestRule701_20a_EveryPlayerSeesTheHandOneOfItsCardsIsChosenFrom checks that a player who "reveals their hand" for another to choose the card they discard shows every player all of it:
// the cards that can't be chosen, and a hand that leaves no choice (609.3). A player who chooses what they discard shows nothing.
func TestRule701_20a_EveryPlayerSeesTheHandOneOfItsCardsIsChosenFrom(t *testing.T) {
	t.Parallel()

	nonland := model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}
	for name, tc := range map[string]struct {
		how          model.Discarding
		hand         []string
		owner, other []string // what is left of it, as they see it
	}{
		"a_choice":     {how: model.Discarding{N: 1, Filter: nonland, YouChoose: true}, hand: []string{"Hill Giant", "Island", "Typhoid Rats"}, owner: []string{"Island", "Typhoid Rats"}, other: []string{"Island", "Typhoid Rats"}},
		"no_choice":    {how: model.Discarding{N: 1, Filter: nonland, YouChoose: true}, hand: []string{"Hill Giant", "Island"}, owner: []string{"Island"}, other: []string{"Island"}},
		"owner_choice": {how: model.Discarding{N: 1}, hand: []string{"Hill Giant", "Island"}, owner: []string{"Island"}, other: []string{""}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startKnowing(t, func(ctx model.Ctx) { ctx.Discard(tc.how, 1) })
			engine.PutInHand(g, 1, tc.hand...)
			castKnowing(t, g, 0)

			wantSeen(t, g, g.Hand(1), [][]string{tc.other, tc.owner, tc.other})
		})
	}
}

// TestRule701_23a_OnlyThePlayerWhoSearchesSeesTheLibrary checks that the player searching their library sees all of it as they choose (701.23a), and no other player does,
// who doesn't learn which card was found either, though every player knew where it was: they see it only if it is revealed (701.23e). Then the library is shuffled, and known to none (701.24a).
func TestRule701_23a_OnlyThePlayerWhoSearchesSeesTheLibrary(t *testing.T) {
	t.Parallel()

	const reveal, tutor, revealingTutor = 0, 1, 2
	for name, tc := range map[string]struct {
		spell   int
		another string // what another player sees in the hand
	}{
		"unrevealed": {spell: tutor, another: ""},
		"revealed":   {spell: revealingTutor, another: "Grizzly Bears"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			searched := 0
			chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionSearch {
					return nil
				}
				searched++
				wantSeen(t, engine.Referee(v), v.Library(0), [][]string{{"Forest", "Hill Giant", "Grizzly Bears"}, {"", "", ""}, {"", "", ""}})
				return []int{0}
			}}
			search := func(ctx model.Ctx, show func(ids ...model.ObjectID)) {
				found := ctx.Search(ctx.You(), 1, model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == "Grizzly Bears" }})
				show(found...)
				ctx.PutIntoHand(found...)
				ctx.Shuffle(ctx.You())
			}
			g := startKnowingWith(t, chooser,
				func(ctx model.Ctx) { ctx.Reveal(ctx.LookAtTop(ctx.You(), 1)...) },
				func(ctx model.Ctx) { search(ctx, func(...model.ObjectID) {}) },
				func(ctx model.Ctx) { search(ctx, ctx.Reveal) })
			castKnowing(t, g, reveal)
			castKnowing(t, g, tc.spell)

			if searched == 0 {
				t.Error("player 0 was asked no card of the search, want one")
			}
			wantSeen(t, g, g.Hand(0), [][]string{{"Grizzly Bears"}, {tc.another}, {tc.another}})
			wantSeen(t, g, g.Library(0), [][]string{{"", ""}, {"", ""}, {"", ""}})
		})
	}
}

// TestRule406_3_ThePlayerWhoLookedAtACardExiledFaceDownGoesOnLookingAtIt checks that a player who looked at the cards of their library and exiled one of them face down may look at it there,
// face down all the same, and that no other player may (406.3); nor may anyone look at one that was exiled face down unseen.
func TestRule406_3_ThePlayerWhoLookedAtACardExiledFaceDownGoesOnLookingAtIt(t *testing.T) {
	t.Parallel()

	const look, exile = 0, 1
	for name, tc := range map[string]struct {
		casts    []int
		own      string // what the player sees in exile
		creature bool
	}{
		"looked_at": {casts: []int{look, exile}, own: "Grizzly Bears", creature: true},
		"unseen":    {casts: []int{exile}, own: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var top model.ObjectID
			g := startKnowing(t, func(ctx model.Ctx) { ctx.LookAtTop(ctx.You(), 2) }, func(ctx model.Ctx) { ctx.ExileFaceDown(top) })
			top = g.Library(0)[2]
			for _, spell := range tc.casts {
				castKnowing(t, g, spell)
			}

			wantSeen(t, g, g.Exile(), [][]string{{tc.own}, {""}, {""}})
			o, ok := g.ViewOf(0).Object(g.Exile()[0])
			if !ok || !o.FaceDown || o.Types.Has(model.CardTypeCreature) != tc.creature {
				t.Errorf("Object(the card exiled) of player 0's view = %+v, %t, want it face down, a creature = %t", o, ok, tc.creature)
			}
		})
	}
}

// TestRule400_2_ACardSeenInAPublicZoneStaysKnownInTheHandOrOnTheLibrary checks that every player, who saw a card in a public zone (400.2), goes on seeing it in the hand it goes to,
// or on top of the library it is put on.
func TestRule400_2_ACardSeenInAPublicZoneStaysKnownInTheHandOrOnTheLibrary(t *testing.T) {
	t.Parallel()

	stays := func(_ model.Ctx, id model.ObjectID) model.ObjectID { return id }
	toHand := func(ctx model.Ctx, id model.ObjectID) { ctx.ReturnToHand(id) }
	theHand := func(g *engine.Game) []model.ObjectID { return g.Hand(1) }
	theLibrary := func(g *engine.Game) []model.ObjectID { return g.Library(1) }
	inTheHand, onTheLibrary := []string{"Typhoid Rats"}, []string{"", "", "", "Typhoid Rats"}
	for name, tc := range map[string]struct {
		first func(model.Ctx, model.ObjectID) model.ObjectID // where Typhoid Rats of player 1 go from the battlefield, and the object they become
		then  func(model.Ctx, model.ObjectID)
		cards func(*engine.Game) []model.ObjectID
		want  []string // those cards, as every player sees them
	}{
		"from_the_battlefield": {first: stays, then: toHand, cards: theHand, want: inTheHand},
		"from_a_graveyard": {first: func(ctx model.Ctx, id model.ObjectID) model.ObjectID { return ctx.PutIntoGraveyard(id)[0].Became },
			then: toHand, cards: theHand, want: inTheHand},
		"from_exile": {first: func(ctx model.Ctx, id model.ObjectID) model.ObjectID { return ctx.Exile(id)[0].Became },
			then: func(ctx model.Ctx, id model.ObjectID) { ctx.PutIntoHand(id) }, cards: theHand, want: inTheHand},
		"to_a_library": {first: stays, then: func(ctx model.Ctx, id model.ObjectID) { ctx.PutIntoLibrary(model.LibraryPlacement{}, id) },
			cards: theLibrary, want: onTheLibrary},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var rats, there model.ObjectID
			g := startKnowing(t, func(ctx model.Ctx) { there = tc.first(ctx, rats) }, func(ctx model.Ctx) { tc.then(ctx, there) })
			rats = engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
			castKnowing(t, g, 0)
			castKnowing(t, g, 1)

			wantSeen(t, g, tc.cards(g), [][]string{tc.want, tc.want, tc.want})
		})
	}
}

// TestRule708_9_EveryPlayerSeesTheFaceDownPermanentThatLeaves checks that the card of a manifested permanent returned to its owner's hand, which they reveal as they move it (708.9),
// stays known to every player there.
func TestRule708_9_EveryPlayerSeesTheFaceDownPermanentThatLeaves(t *testing.T) {
	t.Parallel()

	var manifested model.ObjectID
	g := startKnowing(t, func(ctx model.Ctx) { ctx.Manifest(ctx.You()) }, func(ctx model.Ctx) { ctx.ReturnToHand(manifested) })
	castKnowing(t, g, 0)
	manifested = g.Permanents(0)[0]
	castKnowing(t, g, 1)

	wantSeen(t, g, g.Hand(0), [][]string{{"Grizzly Bears"}, {"Grizzly Bears"}, {"Grizzly Bears"}})
}

// TestRule401_4_OnlyTheOwnerKnowsWhereCardsPutAtOnceIntoTheirLibraryAre checks that of two permanents put into their owner's library at one time, which every player saw,
// only the owner knows which is where, as they arrange them and don't reveal the order (401.4).
func TestRule401_4_OnlyTheOwnerKnowsWhereCardsPutAtOnceIntoTheirLibraryAre(t *testing.T) {
	t.Parallel()

	var both []model.ObjectID
	g := startKnowing(t, func(ctx model.Ctx) { ctx.PutIntoLibrary(model.LibraryPlacement{}, both...) })
	both = []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Typhoid Rats"), engine.PutOntoBattlefield(g, 1, "Island")}
	castKnowing(t, g, 0)

	unseen := []string{"", "", "", "", ""}
	wantSeen(t, g, g.Library(1), [][]string{unseen, {"", "", "", "Island", "Typhoid Rats"}, unseen})
}

// TestRule406_3_ACardExiledFaceDownStaysKnownInTheHandToThoseWhoSawItAlone checks that a card exiled face down, then put into its owner's hand, is known there to the players who saw it
// before it was turned face down, who go on looking at it in exile (406.3), and to no other but its owner.
func TestRule406_3_ACardExiledFaceDownStaysKnownInTheHandToThoseWhoSawItAlone(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		shows   func(model.Ctx, model.ObjectID)
		another string // what another player sees of the card in the hand
	}{
		"revealed": {shows: func(ctx model.Ctx, id model.ObjectID) { ctx.Reveal(id) }, another: "Grizzly Bears"},
		"unseen":   {shows: func(model.Ctx, model.ObjectID) {}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var card model.ObjectID
			g := startKnowing(t, func(ctx model.Ctx) {
				top := ctx.UnseenTopCards(ctx.You(), 1)[0]
				tc.shows(ctx, top)
				card = ctx.ExileFaceDown(top)[0].Became
			}, func(ctx model.Ctx) { ctx.PutIntoHand(card) })
			castKnowing(t, g, 0)
			castKnowing(t, g, 1)

			wantSeen(t, g, g.Hand(0), [][]string{{"Grizzly Bears"}, {tc.another}, {tc.another}})
		})
	}
}

// TestRule406_3_APlayerForgetsTheHandACardIsPutFaceDownFrom checks that those who saw a hand forget it as one of its cards is cast face down (406.3, 708.2): they would have to guess
// which one is left.
func TestRule406_3_APlayerForgetsTheHandACardIsPutFaceDownFrom(t *testing.T) {
	t.Parallel()

	g := startKnowing(t, func(ctx model.Ctx) { ctx.Reveal(ctx.Hand(ctx.You(), model.ObjectFilter{})...) })
	engine.PutInHand(g, 0, akroma, "Island")
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Mountain")
	}
	castKnowing(t, g, 0)
	mustCastFaceDown(t, g)

	wantSeen(t, g, g.Hand(0), [][]string{{"Island"}, {""}, {""}})
}

// TestRule406_3_APlayerForgetsTheHandACardIsExiledFaceDownFrom checks that those who saw a hand forget it as an effect exiles one of its cards face down, its owner's hand whoever controls
// the effect (406.3): they would have to guess which one is left. One exiled face down from a library leaves them what they know of its owner's hand.
func TestRule406_3_APlayerForgetsTheHandACardIsExiledFaceDownFrom(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	g := startKnowing(t,
		func(ctx model.Ctx) { ctx.Reveal(ctx.Hand(1, model.ObjectFilter{})...) },
		func(ctx model.Ctx) { ctx.ExileFaceDown(ctx.UnseenTopCards(1, 1)...) },
		func(ctx model.Ctx) { ctx.ExileFaceDown(card) })
	engine.PutInHand(g, 1, akroma, "Island")
	card = g.Hand(1)[0]
	castKnowing(t, g, 0)
	castKnowing(t, g, 1)
	wantSeen(t, g, g.Hand(1), [][]string{{akroma, "Island"}, {akroma, "Island"}, {akroma, "Island"}})

	castKnowing(t, g, 2)

	wantSeen(t, g, g.Hand(1), [][]string{{""}, {"Island"}, {""}})
}

// TestRule708_5_APlayerLooksAtTheFaceDownPermanentsTheyControlAlone checks that the controller of a manifested permanent, phased out or not, may look at its card, and no other player,
// not even the one who controlled it before (708.5), while it reads to them all as the 2/2 creature with no name it is (708.2a).
func TestRule708_5_APlayerLooksAtTheFaceDownPermanentsTheyControlAlone(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		then   func(g *engine.Game, id model.ObjectID) func(model.Ctx)
		looker model.PlayerID
	}{
		"its_controller": {then: func(*engine.Game, model.ObjectID) func(model.Ctx) { return func(model.Ctx) {} }, looker: 0},
		"stolen": {then: func(g *engine.Game, id model.ObjectID) func(model.Ctx) {
			engine.Create(g, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
			return func(model.Ctx) {}
		}, looker: 1},
		"phased_out": {then: func(_ *engine.Game, id model.ObjectID) func(model.Ctx) {
			return func(ctx model.Ctx) { ctx.PhaseOut(id) }
		}, looker: 0},
		"stolen_then_phased_out": {then: func(g *engine.Game, id model.ObjectID) func(model.Ctx) {
			engine.Create(g, id, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
			return func(ctx model.Ctx) { ctx.PhaseOut(id) }
		}, looker: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var then func(model.Ctx)
			g := startKnowing(t, func(ctx model.Ctx) { ctx.Manifest(ctx.You()) }, func(ctx model.Ctx) { then(ctx) })
			castKnowing(t, g, 0)
			id := g.Permanents(0)[0]
			then = tc.then(g, id)
			castKnowing(t, g, 1)

			for p := range model.PlayerID(3) {
				under, ok := g.ViewOf(p).LookAtFaceDown(id)
				if want := p == tc.looker; ok != want {
					t.Errorf("LookAtFaceDown(the manifested permanent) of player %d's view returned ok = %t, want %t", p, ok, want)
				}
				if ok && (under.Name != "Grizzly Bears" || !under.FaceDown) {
					t.Errorf("LookAtFaceDown(the manifested permanent) of player %d's view = %+v, want a face-down Grizzly Bears", p, under)
				}
				if o, _ := g.ViewOf(p).Object(id); o.Name != "" || !o.FaceDown {
					t.Errorf("Object(the manifested permanent) of player %d's view = %+v, want it face down with no name", p, o)
				}
			}
		})
	}
}

// TestRule406_3_ACardExiledFaceDownIsLookedAtByWhoLookedAtItAlone checks that the player who looked at a card before it was exiled face down may look at it there, as at a face-down permanent
// they control, and no other; nothing lies under a face-up object, or one no player has had.
func TestRule406_3_ACardExiledFaceDownIsLookedAtByWhoLookedAtItAlone(t *testing.T) {
	t.Parallel()

	var bears model.ObjectID
	g := startKnowing(t, func(ctx model.Ctx) { bears = ctx.ExileFaceDown(ctx.LookAtTop(ctx.You(), 1)...)[0].Became })
	forest := engine.PutOntoBattlefield(g, 0, "Forest")
	castKnowing(t, g, 0)

	for name, tc := range map[string]struct {
		player model.PlayerID
		object model.ObjectID
		under  string
	}{
		"looked_at":      {player: 0, object: bears, under: "Grizzly Bears"},
		"not_looked_at":  {player: 1, object: bears},
		"face_up":        {player: 0, object: forest},
		"no_such_object": {player: 0, object: 999},
	} {
		if under, ok := g.ViewOf(tc.player).LookAtFaceDown(tc.object); ok != (tc.under != "") || under.Name != tc.under {
			t.Errorf("%s: LookAtFaceDown(%d) of player %d's view = %q, %t, want %q", name, tc.object, tc.player, under.Name, ok, tc.under)
		}
	}
}

// TestRule903_3_AFaceDownCommanderIsToldAsOneToWhoMayLookAtItAlone checks that of a manifested commander, a designation of its card that would name it (903.3), only its controller,
// who may look at it (708.5), is told it is one.
func TestRule903_3_AFaceDownCommanderIsToldAsOneToWhoMayLookAtItAlone(t *testing.T) {
	t.Parallel()

	const commander = "Niv-Mizzet, the Firemind"
	var card model.ObjectID
	manifest := instant("Test Manifesting", model.Do(func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{}, card)
		ctx.Manifest(ctx.You())
	}))
	keeping := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionReturnToCommandZone {
			return []int{}
		}
		return nil
	}}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander, Chooser: keeping, Catalog: mustCatalog(t, manifest)}, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{
		{Life: 40, Graveyard: []string{commander}, Commanders: []engine.Commander{{Card: commander}}},
		{Life: 40, Commanders: []engine.Commander{{Card: commander}}},
	}})
	card = g.Graveyard(0)[0]
	mustCastWith(t, g, 0, "Test Manifesting", engine.CastChoices{})
	passAll(t, g)
	manifested := g.Permanents(0)[0]

	for p, told := range map[model.PlayerID]bool{0: true, 1: false} {
		if o, ok := g.ViewOf(p).Object(manifested); !ok || o.Commander != told {
			t.Errorf("Object(the manifested commander) of player %d's view = %+v, %t, want Commander = %t", p, o, ok, told)
		}
	}
}

// TestCloneKnowsApart checks that what the players of a clone learn, those of its original don't, nor the other way round (#113).
func TestCloneKnowsApart(t *testing.T) {
	t.Parallel()

	g := startKnowing(t, func(ctx model.Ctx) { ctx.LookAtTop(ctx.You(), 1) }, func(ctx model.Ctx) { ctx.Reveal(ctx.LookAtTop(ctx.You(), 1)...) }, func(ctx model.Ctx) { ctx.Shuffle(0) })
	castKnowing(t, g, 0)
	clone := g.Clone()
	castKnowing(t, clone, 1)
	wantSeen(t, g, g.Library(0), [][]string{{"", "", "Grizzly Bears"}, {"", "", ""}, {"", "", ""}})
	castKnowing(t, g, 2)
	wantSeen(t, g, g.Library(0), [][]string{{"", "", ""}, {"", "", ""}, {"", "", ""}})
	wantSeen(t, clone, clone.Library(0), [][]string{{"", "", "Grizzly Bears"}, {"", "", "Grizzly Bears"}, {"", "", "Grizzly Bears"}})
}

// TestFingerprintTellsWhatThePlayersKnow checks that two games that differ only by what their players know have different fingerprints (#113),
// and that one whose players know nothing says nothing of it.
func TestFingerprintTellsWhatThePlayersKnow(t *testing.T) {
	t.Parallel()

	const line = "\nknown "
	fingerprint := func(looks func(model.Ctx)) string {
		g := startKnowing(t, looks)
		castKnowing(t, g, 0)
		return g.Fingerprint().String()
	}
	nobody := fingerprint(func(model.Ctx) {})
	one := fingerprint(func(ctx model.Ctx) { ctx.LookAtTop(ctx.You(), 1) })
	every := fingerprint(func(ctx model.Ctx) { ctx.Reveal(ctx.LookAtTop(ctx.You(), 1)...) })
	if strings.Contains(nobody, line) {
		t.Errorf("Fingerprint() of a game whose players know nothing has a line %q, want none", line)
	}
	if one == nobody || every == one {
		t.Errorf("Fingerprint() is the same of games in which nobody, one player and every player know a card, want three")
	}
}

// startKnowing starts a game of three players in player 0's main phase, each with a library of a Forest under a Hill Giant under a Grizzly Bears,
// whose catalog holds an instant of each of the effects, which [castKnowing] has player 0 cast.
func startKnowing(t *testing.T, effects ...func(model.Ctx)) *engine.Game {
	t.Helper()

	return startKnowingWith(t, nil, effects...)
}

// startKnowingWith is [startKnowing] for players who choose with the chooser.
func startKnowingWith(t *testing.T, chooser engine.Chooser, effects ...func(model.Ctx)) *engine.Game {
	t.Helper()

	own := make([]*model.OracleCard, len(effects))
	for i, effect := range effects {
		own[i] = instant(knowingSpell(i), model.Do(effect))
	}
	player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Hill Giant", "Grizzly Bears")}
	return mustStartAt(t, engine.Config{Chooser: chooser, Catalog: mustCatalog(t, own...)},
		engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{player, player, player}})
}

// knowingSpell returns the name of the instant of the i-th effect of [startKnowing].
func knowingSpell(i int) string { return "Test Knowing " + string(rune('A'+i)) }

// castKnowing has player 0 cast the instant of the i-th effect of [startKnowing], and everyone let it resolve.
func castKnowing(t *testing.T, g *engine.Game, i int) {
	t.Helper()

	mustCastWith(t, g, 0, knowingSpell(i), engine.CastChoices{})
	passAll(t, g)
}

// wantSeen reports an error unless each player's view reads the cards as want says, by the player: their names, "" for one they don't see.
func wantSeen(t *testing.T, g *engine.Game, ids []model.ObjectID, want [][]string) {
	t.Helper()

	for p, names := range want {
		if diff := cmp.Diff(names, seenNames(g.ViewOf(model.PlayerID(p)), ids)); diff != "" {
			t.Errorf("the cards %v as player %d sees them mismatch (-want +got):\n%s", ids, p, diff)
		}
	}
}

// seenNames returns the names of the objects as the view reads them, "" for one it doesn't show.
func seenNames(v engine.PlayerView, ids []model.ObjectID) []string {
	names := make([]string, len(ids))
	for i, id := range ids {
		o, _ := v.Object(id)
		names[i] = o.Name
	}
	return names
}
