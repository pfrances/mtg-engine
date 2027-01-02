package engine_test

// The owner of a face-down permanent or spell reveals it to all players as it leaves the battlefield or the stack, and as the game ends (708.9).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule708_9_EveryPlayerIsShownTheFaceDownPermanentThatIsGone checks that every player may look at the card of a manifested permanent once it has been exiled, or shuffled away, or put
// into a library in a random order with another, or once its owner has left the game (708.9).
func TestRule708_9_EveryPlayerIsShownTheFaceDownPermanentThatIsGone(t *testing.T) {
	t.Parallel()

	shuffledAway := func(ctx model.Ctx, id model.ObjectID) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, id)
		ctx.Shuffle(ctx.You())
	}
	atRandom := func(ctx model.Ctx, id model.ObjectID) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom, RandomOrder: true}, id, ctx.Permanents(model.ObjectFilter{})[1])
	}
	for name, leaves := range map[string]func(*testing.T, *engine.Game, *func(model.Ctx), model.ObjectID){
		"exiled": func(t *testing.T, g *engine.Game, then *func(model.Ctx), id model.ObjectID) {
			t.Helper()
			*then = func(ctx model.Ctx) { ctx.Exile(id) }
			castKnowing(t, g, 1)
		},
		"shuffled_away": func(t *testing.T, g *engine.Game, then *func(model.Ctx), id model.ObjectID) {
			t.Helper()
			*then = func(ctx model.Ctx) { shuffledAway(ctx, id) }
			castKnowing(t, g, 1)
		},
		"put_at_random_with_another": func(t *testing.T, g *engine.Game, then *func(model.Ctx), id model.ObjectID) {
			t.Helper()
			engine.PutOntoBattlefield(g, 0, "Island")
			*then = func(ctx model.Ctx) { atRandom(ctx, id) }
			castKnowing(t, g, 1)
		},
		"its_owner_gone": func(t *testing.T, g *engine.Game, _ *func(model.Ctx), _ model.ObjectID) {
			t.Helper()
			mustConcede(t, g, 0)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var then func(model.Ctx)
			g := startKnowing(t, func(ctx model.Ctx) { ctx.Manifest(ctx.You()) }, func(ctx model.Ctx) { then(ctx) })
			castKnowing(t, g, 0)
			id := g.Permanents(0)[0]
			wantLookedUnder(t, g, id, true, false, false)

			leaves(t, g, &then, id)

			wantLookedUnder(t, g, id, true, true, true)
		})
	}
}

// TestRule708_9_EveryPlayerIsShownTheFaceDownSpellThatIsCountered checks that every player may look at the card of a spell cast face down once it has been countered (708.9).
func TestRule708_9_EveryPlayerIsShownTheFaceDownSpellThatIsCountered(t *testing.T) {
	t.Parallel()

	var spell model.ObjectID
	g := startKnowing(t, func(ctx model.Ctx) { ctx.Counter(spell) })
	engine.PutInHand(g, 0, akroma)
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Mountain")
	}
	spell = mustCastFaceDown(t, g)
	wantLookedUnder(t, g, spell, true, false, false)

	castKnowing(t, g, 0)

	wantLookedUnder(t, g, spell, true, true, true)
}

// TestRule708_9_AFaceDownSpellThatResolvesIsNotRevealed checks that a spell cast face down that enters the battlefield is shown to nobody, the permanent it becomes being face down still (708.9).
func TestRule708_9_AFaceDownSpellThatResolvesIsNotRevealed(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, morphStart(3))
	spell := mustCastFaceDown(t, g)
	passAll(t, g)

	wantLookedUnder(t, g, spell, true, false)
	wantLookedUnder(t, g, g.Permanents(0)[3], true, false)
}

// TestRule708_9_EveryPlayerIsShownTheFaceDownPermanentsAsTheGameEnds checks that once the game is over, every player may look at the card of a face-down permanent (708.9).
func TestRule708_9_EveryPlayerIsShownTheFaceDownPermanentsAsTheGameEnds(t *testing.T) {
	t.Parallel()

	g := startKnowing(t, func(ctx model.Ctx) { ctx.Manifest(ctx.You()) })
	castKnowing(t, g, 0)
	id := g.Permanents(0)[0]
	mustConcede(t, g, 1)
	wantLookedUnder(t, g, id, true, false, false)

	mustConcede(t, g, 2)

	wantLookedUnder(t, g, id, true, true, true)
}

// wantLookedUnder reports an error unless each player, by want, may look at the face-down object's card.
func wantLookedUnder(t *testing.T, g *engine.Game, id model.ObjectID, want ...bool) {
	t.Helper()

	for p, may := range want {
		if _, ok := g.ViewOf(model.PlayerID(p)).LookAtFaceDown(id); ok != may {
			t.Errorf("ViewOf(%d).LookAtFaceDown(%d) returned ok = %t, want %t", p, id, ok, may)
		}
	}
}
