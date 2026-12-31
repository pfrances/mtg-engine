package engine_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule601_2c_OtherTargetsDifferFromThoseOfTheEarlierInstances checks 601.2c, 115.3: the same object may be chosen once for each instance of the word "target",
// unless the text says "other".
func TestRule601_2c_OtherTargetsDifferFromThoseOfTheEarlierInstances(t *testing.T) {
	t.Parallel()

	g, ids := mustRetargetingGame(t, retargeting{offered: map[model.ObjectID][]model.ObjectID{}}, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapOthers())
	ox, elk, yak := model.TargetObject(ids[0]), model.TargetObject(ids[1]), model.TargetObject(ids[2])

	err := g.CastSpell(0, engine.PutInHand(g, 0, "Zap Others")[0], engine.CastChoices{Targets: [][]model.Target{{ox}, {ox}}})

	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("Cast(Zap Others at the Ox twice) = %v, want %v", err, engine.ErrIllegalTarget)
	}
	mustCastWith(t, g, 0, "Zap Others", engine.CastChoices{Targets: [][]model.Target{{ox}, {elk, yak}}})
	mustResolveStack(t, g)
	if got, want := damages(g, ids), []int{2, 1, 1}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v", got, want)
	}
}

// TestRule115_3_NewTargetsOfACopyStayOtherThanThoseOfItsOtherInstances checks 115.3, 115.7e, 707.10c: neither the first target of a copy nor the "other" one
// may become what the other one is.
func TestRule115_3_NewTargetsOfACopyStayOtherThanThoseOfItsOtherInstances(t *testing.T) {
	t.Parallel()

	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapOthers(), copyAnew(func(model.Ctx) {}))
	ox, elk, yak := ids[0], ids[1], ids[2]

	mustCastWith(t, g, 0, "Zap Others", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ox)}, {model.TargetObject(elk)}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if want := map[model.ObjectID][]model.ObjectID{ox: {ox, yak}, elk: {elk, yak}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// zapOthers is a spell "Deals 2 damage to target creature and 1 damage to each of up to two other target creatures".
func zapOthers() *model.OracleCard {
	creature := model.AsRecipient(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}))
	return instant("Zap Others", model.OnTwo(creature, model.Other(model.UpTo(2, creature)), func(ctx model.Ctx, one, others []model.Recipient) {
		ctx.Damage(ctx.Source(), 2, one...)
		ctx.Damage(ctx.Source(), 1, others...)
	}))
}
