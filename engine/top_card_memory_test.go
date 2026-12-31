package engine_test

// A player who was shown the top card of a library goes on knowing it for as long as they can follow it (401.5).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule401_5_ATopCardGoesOnBeingSeenOnceItIsNotShown checks that those Garruk's Horde or Augur of Autumn showed the top card of a library to go on seeing it,
// once the permanent has left the battlefield, or a card has been put on it: every player for the Horde, whose "you" plays with it revealed, and for the Augur its "you" alone (401.5).
func TestRule401_5_ATopCardGoesOnBeingSeenOnceItIsNotShown(t *testing.T) {
	t.Parallel()

	destroy := func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(model.ObjectFilter{})[0]) }
	cover := func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, ctx.Permanents(model.ObjectFilter{})[1])
	}
	tests := []struct {
		name       string
		permanents []string
		effect     func(model.Ctx)
		want       [][]string // by the player, the card that was on top
	}{
		{name: "revealed_static_gone", permanents: []string{"Garruk's Horde"}, effect: destroy, want: [][]string{{"Grizzly Bears"}, {"Grizzly Bears"}}},
		{name: "looked_at_static_gone", permanents: []string{"Augur of Autumn"}, effect: destroy, want: [][]string{{"Grizzly Bears"}, {""}}},
		{name: "revealed_covered", permanents: []string{"Garruk's Horde", "Island"}, effect: cover, want: [][]string{{"Grizzly Bears"}, {"Grizzly Bears"}}},
		{name: "looked_at_covered", permanents: []string{"Augur of Autumn", "Island"}, effect: cover, want: [][]string{{"Grizzly Bears"}, {""}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := startRevealing(t, tc.permanents, tc.effect)
			top := topCard(g)
			castKnowing(t, g, 0)

			wantSeen(t, g, []model.ObjectID{top}, tc.want)
		})
	}
}

// TestRule701_24a_AShownTopCardIsForgottenOnceItsLibraryIsShuffled checks that nobody sees the card Garruk's Horde revealed once its library has been shuffled with the Horde gone,
// and that the card the shuffle leaves on top, shown while the Horde is there, goes on being seen (701.24a, 401.5).
func TestRule701_24a_AShownTopCardIsForgottenOnceItsLibraryIsShuffled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		effect func(model.Ctx)
		want   func(name string) [][]string // by the player, the card the shuffle left on top, of that name
	}{
		{name: "shuffled_once_the_horde_is_gone", effect: func(ctx model.Ctx) {
			ctx.Destroy(ctx.Permanents(model.ObjectFilter{})[0])
			ctx.Shuffle(ctx.You())
		}, want: func(string) [][]string { return [][]string{{""}, {""}} }},
		{name: "shuffled_before_the_horde_is_gone", effect: func(ctx model.Ctx) {
			ctx.Shuffle(ctx.You())
			ctx.Destroy(ctx.Permanents(model.ObjectFilter{})[0])
		}, want: func(name string) [][]string { return [][]string{{name}, {name}} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := startRevealing(t, []string{"Garruk's Horde"}, tc.effect)
			castKnowing(t, g, 0)

			o, _ := g.Object(topCard(g))
			wantSeen(t, g, []model.ObjectID{topCard(g)}, tc.want(o.Name))
		})
	}
}

// TestRule401_5_ACardReorderedToTheTopIsSeenOnceItIsNotShown checks that every player goes on seeing the card a spell has had their owner put on top of a library
// that Garruk's Horde reveals, once the same spell has destroyed the Horde (401.5).
func TestRule401_5_ACardReorderedToTheTopIsSeenOnceItIsNotShown(t *testing.T) {
	t.Parallel()

	reversing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Ordered {
			return []int{1, 0}
		}
		return nil
	}}
	g := startKnowingWith(t, reversing, func(ctx model.Ctx) {
		ctx.PutBackInAnyOrder(ctx.You(), 2)
		ctx.Destroy(ctx.Permanents(model.ObjectFilter{})[0])
	})
	engine.PutOntoBattlefield(g, 0, "Garruk's Horde")
	castKnowing(t, g, 0)

	wantSeen(t, g, []model.ObjectID{topCard(g)}, [][]string{{"Hill Giant"}, {"Hill Giant"}, {"Hill Giant"}})
}

// TestRule401_5_ADiscardPutOnTopShowsNoCardUnderTheNewTop checks that the cards Library of Leng has their owner discard on top of a library that Garruk's Horde reveals
// aren't shown before their owner has arranged them (401.4): the other player sees the new top one, and not the one under it (401.5).
func TestRule401_5_ADiscardPutOnTopShowsNoCardUnderTheNewTop(t *testing.T) {
	t.Parallel()

	g := startDiscardingToTop(t, 1)
	castKnowing(t, g, 0)

	// the Forest was revealed before it was covered
	wantSeen(t, g, g.Library(0), [][]string{{"Forest", "Hill Giant", "Grizzly Bears"}, {"Forest", "", "Grizzly Bears"}})
}

// TestRule401_5_PlayersDiscardingOnTopAtOnceShowNoCardUnderTheNewTops checks the same of two players who discard at once, each arranging their cards in turn (101.4).
func TestRule401_5_PlayersDiscardingOnTopAtOnceShowNoCardUnderTheNewTops(t *testing.T) {
	t.Parallel()

	g := startDiscardingToTop(t, 2)
	castKnowing(t, g, 0)

	wantSeen(t, g, g.Library(0), [][]string{{"Forest", "Hill Giant", "Grizzly Bears"}, {"Forest", "", "Grizzly Bears"}})
	wantSeen(t, g, g.Library(1), [][]string{{"Forest", "", "Grizzly Bears"}, {"Forest", "Hill Giant", "Grizzly Bears"}})
}

// startDiscardingToTop starts a game of two players in which the first discarders of them control Garruk's Horde and Library of Leng, and player 0 can cast a spell
// that has those discard their hands, which they put on top of their libraries and arrange in the reverse of the order offered.
func startDiscardingToTop(t *testing.T, discarders int) *engine.Game {
	t.Helper()

	reversing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		switch c.Purpose.Action { //nolint:exhaustive // the others are the default chooser's
		case model.ActionPutDiscardOnTop:
			return []int{0}
		case model.ActionPutOnTop:
			var order []int
			for i := range c.Options {
				order = append([]int{i}, order...)
			}
			return order
		}
		return nil
	}}
	discard := model.Do(func(ctx model.Ctx) {
		ctx.Discard(model.Discarding{Hand: true}, []model.PlayerID{0, 1}[:discarders]...)
	})
	start := engine.Start{Turn: 3, Step: model.StepPrecombatMain}
	for p := range 2 {
		player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest")}
		if p < discarders {
			player.Hand = []string{"Hill Giant", "Grizzly Bears"}
			for _, card := range []string{"Garruk's Horde", "Library of Leng"} {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: card, Owner: model.PlayerID(p), EnteredUnder: model.PlayerID(p)})
			}
		}
		start.Players = append(start.Players, player)
	}
	return mustStartAt(t, engine.Config{Chooser: reversing, Catalog: mustCatalog(t, instant(knowingSpell(0), discard))}, start)
}
