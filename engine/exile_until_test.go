package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule610_3_ACardExiledFromAGraveyardReturnsToIt checks 610.3: an object exiled until a permanent leaves the battlefield returns to the zone it was exiled from.
func TestRule610_3_ACardExiledFromAGraveyardReturnsToIt(t *testing.T) {
	t.Parallel()

	vault := model.Permanent(model.CopiableValues{
		Name: "Test Vault", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.ExileUntilSourceLeaves(ctx.Graveyard(ctx.You(), model.ObjectFilter{})...)
			})},
		},
	})
	demolish := instant("Test Demolish", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) }))
	g := newPlayerGame(t, 0, nil, demolish)
	id := engine.PutCardOntoBattlefield(g, 0, vault)
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	mustActivate(t, g, id)
	passAll(g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Fatalf("Exile() = %q, want the Grizzly Bears", got)
	}

	mustCastWith(t, g, 0, "Test Demolish", engine.CastChoices{Targets: oneEach(model.TargetObject(id))})
	passAll(g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Graveyard(0) = %q, want the Grizzly Bears back", got)
	}
	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none", names(g, got))
	}
}

// monarchJailerStart is two players with a crown each, player 0 having a Test Jailer and player 1 the Grizzly Bears it exiles; it returns the game, and how player 0 activates the Jailer's ability on the Bears.
func monarchJailerStart(t *testing.T) (g *engine.Game, exile func()) {
	t.Helper()

	jailer := model.Permanent(model.CopiableValues{
		Name: "Test Jailer", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
			ctx.ExileUntilOpponentBecomesMonarch(ids...)
		})}},
	})
	s := crownStart(2, permanentOfPlayer(0, "Test Jailer"), permanentOfPlayer(1, "Grizzly Bears"))
	g = mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), jailer)}, s)
	return g, func() {
		t.Helper()

		mustPassToPlayer(t, g, 0)
		choices := engine.CastChoices{Targets: oneEach(model.TargetObject(mustPermanentNamed(t, g, "Grizzly Bears")))}
		if err := g.ActivateAbility(0, mustPermanentNamed(t, g, "Test Jailer"), 0, choices); err != nil {
			t.Fatalf("ActivateAbility(0, Test Jailer) returned unexpected error: %v", err)
		}
	}
}

func wantExile(t *testing.T, g *engine.Game, want ...string) {
	t.Helper()

	if got := names(g, g.Exile()); !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestRule610_3_AnExileUntilAnOpponentBecomesTheMonarchReturnsTheObjectAsOneDoes checks 610.3 and 610.3c.
func TestRule610_3_AnExileUntilAnOpponentBecomesTheMonarchReturnsTheObjectAsOneDoes(t *testing.T) {
	t.Parallel()

	g, exile := monarchJailerStart(t)
	exile()
	passRound(g)
	wantExile(t, g, "Grizzly Bears")

	mustCrown(t, g, 1)

	wantExile(t, g)
	if got := names(g, g.Permanents(1)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Permanents(1) = %q, want the Grizzly Bears back", got)
	}
}

// TestRule610_3b_NothingIsExiledOnceAnOpponentHasBecomeTheMonarch checks 610.3b: the opponent is crowned with the ability on the stack, and the crown is taken back before it resolves.
func TestRule610_3b_NothingIsExiledOnceAnOpponentHasBecomeTheMonarch(t *testing.T) {
	t.Parallel()

	g, exile := monarchJailerStart(t)
	exile()
	mustCrown(t, g, 1)
	mustCrown(t, g, 0)
	passAll(g)

	wantExile(t, g)
}

// TestRule610_3b_AnOpponentWhoWasTheMonarchAlreadyDoesntCount checks 610.3b.
func TestRule610_3b_AnOpponentWhoWasTheMonarchAlreadyDoesntCount(t *testing.T) {
	t.Parallel()

	g, exile := monarchJailerStart(t)
	mustCrown(t, g, 1)
	exile()
	passRound(g)

	wantMonarch(t, g, 1)
	wantExile(t, g, "Grizzly Bears")
}
