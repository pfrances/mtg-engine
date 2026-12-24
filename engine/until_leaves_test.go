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
