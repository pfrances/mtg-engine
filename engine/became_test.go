package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule400_7j_AnObjectThatMovedIsFoundOnlyInAPublicZone checks what an effect finds of a permanent that left the battlefield.
func TestRule400_7j_AnObjectThatMovedIsFoundOnlyInAPublicZone(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		move  func(ctx model.Ctx, id model.ObjectID) []model.LeftZone
		found bool
	}{
		{name: "graveyard", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone { return ctx.Destroy(id) }, found: true},
		{name: "exile", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone { return ctx.Exile(id) }, found: true},
		{name: "hand", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone { return ctx.ReturnToHand(id) }},
		{name: "library", move: func(ctx model.Ctx, id model.ObjectID) []model.LeftZone {
			return ctx.PutIntoLibrary(model.LibraryPlacement{}, id)
		}},
		{name: "not moved", move: func(model.Ctx, model.ObjectID) []model.LeftZone { return nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var watched model.ObjectID
			var found bool
			g := mustNewGameToProbePlayer1(t, func(ctx model.Ctx) {
				tc.move(ctx, watched)
				_, found = ctx.Became(watched)
			})
			watched = g.Permanents(0)[0]
			mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
			resolveStack(t, g)

			if found != tc.found {
				t.Errorf("Became(the permanent) found = %t, want %t", found, tc.found)
			}
		})
	}
}

// TestRule400_7j_NothingIsFoundOfNoObjectOrPastTheResolution checks [model.Ctx] on what an object became: nothing for no object of the game, and nothing once the
// resolution is over, of one that was found during it.
func TestRule400_7j_NothingIsFoundOfNoObjectOrPastTheResolution(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	var permanent model.ObjectID
	var moved, unknown bool
	probe := instant("Probe", model.Do(func(ctx model.Ctx) {
		kept = ctx
		ctx.Destroy(permanent)
		_, moved = ctx.Became(permanent)
		_, unknown = ctx.Became(1 << 20)
	}))
	start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"})
	start.Players[0].Hand = []string{"Probe"}
	// Unreplayable, so that the Ctx kept is the game's own.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe), Unreplayable: true}, start)
	permanent = g.Permanents(0)[0]
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)

	_, after := kept.Became(permanent)
	if !moved || unknown || after {
		t.Errorf("Became found a moved permanent %t, no object %t and one past the resolution %t, want true, false, false", moved, unknown, after)
	}
}
