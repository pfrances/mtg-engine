package engine_test

// A revealed card reordered in its library stops being revealed and becomes a new object (701.20d).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule701_20d_TheRevealedTopCardPutOnTheBottomIsANewObject checks that the card Garruk's Horde reveals is a new object as soon as it is put on the bottom
// of its library, which the effect that put it there names.
func TestRule701_20d_TheRevealedTopCardPutOnTheBottomIsANewObject(t *testing.T) {
	t.Parallel()

	var put []model.LeftZone
	g := startRevealing(t, []string{"Garruk's Horde"}, func(ctx model.Ctx) {
		put = ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, ctx.UnseenTopCards(ctx.You(), 1)...)
	})
	top := topCard(g)
	castKnowing(t, g, 0)

	wantRenewed(t, g, g.Library(0)[0], top, put[0])
}

// TestRule701_20d_CardsAnEffectRevealedPutOnTheBottomAreNewObjects checks that the cards a spell reveals are new objects once it puts them on the bottom of the library.
func TestRule701_20d_CardsAnEffectRevealedPutOnTheBottomAreNewObjects(t *testing.T) {
	t.Parallel()

	var put []model.LeftZone
	var revealed []model.ObjectID
	g := startKnowing(t, func(ctx model.Ctx) {
		revealed = ctx.UnseenTopCards(ctx.You(), 2)
		ctx.Reveal(revealed...)
		put = ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, revealed...)
	})
	castKnowing(t, g, 0)

	library := g.Library(0)
	for i, left := range put {
		wantRenewed(t, g, library[1-i], revealed[i], left) // the first one highest
	}
}

// TestRule701_20d_ARevealedCardLeftWhereItWasIsTheSameObject checks that a revealed card an effect puts where it already is isn't reordered,
// and that one the effect of an earlier spell revealed is revealed no longer.
func TestRule701_20d_ARevealedCardLeftWhereItWasIsTheSameObject(t *testing.T) {
	t.Parallel()

	reveal := func(ctx model.Ctx) { ctx.Reveal(ctx.UnseenTopCards(ctx.You(), 1)...) }
	put := func(at model.LibraryPosition) func(model.Ctx) {
		return func(ctx model.Ctx) {
			ctx.PutIntoLibrary(model.LibraryPlacement{At: at}, ctx.UnseenTopCards(ctx.You(), 1)...)
		}
	}
	for name, tc := range map[string]struct {
		effects []func(model.Ctx)
		index   int // where the card is once they resolved, the bottom one first
	}{
		"put_on_top":                   {effects: []func(model.Ctx){func(ctx model.Ctx) { reveal(ctx); put(model.LibraryPositionTop)(ctx) }}, index: 2},
		"revealed_by_an_earlier_spell": {effects: []func(model.Ctx){reveal, put(model.LibraryPositionBottom)}, index: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := startKnowing(t, tc.effects...)
			top := topCard(g)
			for i := range tc.effects {
				castKnowing(t, g, i)
			}

			if got := g.Library(0)[tc.index]; got != top {
				t.Errorf("the card is object %d, want %d still", got, top)
			}
		})
	}
}

// TestRule701_20d_RevealedCardsReorderedOnTopAreNewObjects checks that the cards a spell reveals are new objects once it has their owner put them back on top
// of the library in the other order, which their owner, who looked at them, knows in their place (401.4).
func TestRule701_20d_RevealedCardsReorderedOnTopAreNewObjects(t *testing.T) {
	t.Parallel()

	reversing := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Ordered {
			return []int{1, 0}
		}
		return nil
	}}
	g := startKnowingWith(t, reversing, func(ctx model.Ctx) {
		ctx.Reveal(ctx.UnseenTopCards(ctx.You(), 2)...)
		ctx.PutBackInAnyOrder(ctx.You(), 2)
	})
	before := g.Library(0)
	castKnowing(t, g, 0)

	after := g.Library(0)
	if after[1] == before[2] || after[2] == before[1] {
		t.Errorf("Library(0) = %v, want new objects in place of %v", after, before[1:])
	}
	wantSeen(t, g, after, [][]string{{"", "Grizzly Bears", "Hill Giant"}, {"", "", ""}, {"", "", ""}})
}

// wantRenewed reports an error unless the card is another object than was, the one the move says it became.
func wantRenewed(t *testing.T, g *engine.Game, card, was model.ObjectID, left model.LeftZone) {
	t.Helper()

	if card == was || left.Became != card {
		t.Errorf("the card put into Library(0) = %v is object %d, was %d, and the move returned %+v, want a new object the move names", g.Library(0), card, was, left)
	}
}
