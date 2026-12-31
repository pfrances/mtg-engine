package engine_test

import (
	"errors"
	"fmt"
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

// TestRule115_3_NewTargetsOfACopyStayOtherThanThoseOfItsOtherInstances checks 115.3, 115.7e, 707.10c: the first target of a copy may become what the "other" one is,
// which may then change, but the "other" one may not become what the first one stays.
func TestRule115_3_NewTargetsOfACopyStayOtherThanThoseOfItsOtherInstances(t *testing.T) {
	t.Parallel()

	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapOthers(), copyAnew(func(model.Ctx) {}))
	ox, elk, yak := ids[0], ids[1], ids[2]

	mustCastWith(t, g, 0, "Zap Others", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ox)}, {model.TargetObject(elk)}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if want := map[model.ObjectID][]model.ObjectID{ox: {ox, elk, yak}, elk: {elk, yak}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// TestRule115_7e_NewTargetsOfACopyMayMoveFromOneInstanceToAnother checks 115.7e, 707.10c: only the final set counts, so the two targets of a copy may be swapped,
// though one of its instances says "other": once the first has become the Elk, the other has only the Ox left, and nothing is asked for it.
func TestRule115_7e_NewTargetsOfACopyMayMoveFromOneInstanceToAnother(t *testing.T) {
	t.Parallel()

	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk")}, zapOthers(), copyAnew(func(model.Ctx) {}))
	ox, elk := ids[0], ids[1]
	r.to[ox] = elk
	mustCastWith(t, g, 0, "Zap Others", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ox)}, {model.TargetObject(elk)}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if got, want := damages(g, ids), []int{3, 3}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v: 2 and 1 from the spell, 1 and 2 from its copy", got, want)
	}
	if want := map[model.ObjectID][]model.ObjectID{ox: {ox, elk}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// TestRule115_7e_ANewTargetOfACopyLeavesEachLaterOneALegalOne checks 115.7e: the first target of a copy isn't offered the flyer the "other" one is, which no other flyer
// could replace.
func TestRule115_7e_ANewTargetOfACopyLeavesEachLaterOneALegalOne(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	flyer := creature
	flyer.Keywords = model.NewKeywordSet(model.KeywordFlying)
	zapBoth := instant("Zap Both", model.OnTwo(model.TargetPermanent(creature), model.Other(model.UpTo(1, model.TargetPermanent(flyer))), func(model.Ctx, []model.ObjectID, []model.ObjectID) {}))
	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Bird", model.KeywordFlying), sturdy("Yak")}, zapBoth, copyAnew(func(model.Ctx) {}))
	ox, bird, yak := ids[0], ids[1], ids[2]

	mustCastWith(t, g, 0, "Zap Both", engine.CastChoices{Targets: oneEach(model.TargetObject(ox), model.TargetObject(bird))})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if want := map[model.ObjectID][]model.ObjectID{ox: {ox, yak}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// TestRule115_7e_AFlyerThatTheOtherTargetAloneCanBeIsNotOfferedToTheEarlierOnes checks 115.7e: the "other" target of a copy is the only flyer, so none of the many
// targets of the instance before it is offered it, and this is found at once.
func TestRule115_7e_AFlyerThatTheOtherTargetAloneCanBeIsNotOfferedToTheEarlierOnes(t *testing.T) {
	t.Parallel()

	const n = 20
	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	flyer := creature
	flyer.Keywords = model.NewKeywordSet(model.KeywordFlying)
	zapAll := instant("Zap All", model.OnTwo(model.Exactly(n, model.TargetPermanent(creature)), model.Other(model.UpTo(1, model.TargetPermanent(flyer))),
		func(model.Ctx, []model.ObjectID, []model.ObjectID) {}))
	creatures := []*model.OracleCard{sturdy("Bird", model.KeywordFlying), sturdy("Yak")}
	for i := range n {
		creatures = append(creatures, sturdy(fmt.Sprintf("Ox %d", i)))
	}
	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, creatures, zapAll, copyAnew(func(model.Ctx) {}))
	bird, oxen := ids[0], ids[2:]
	first := make([]model.Target, n)
	for i, id := range oxen {
		first[i] = model.TargetObject(id)
	}

	mustCastWith(t, g, 0, "Zap All", engine.CastChoices{Targets: [][]model.Target{first, {model.TargetObject(bird)}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if len(r.offered) != n {
		t.Errorf("len(offered) = %d, want %d", len(r.offered), n)
	}
	for former, offered := range r.offered {
		if slices.Contains(offered, bird) {
			t.Errorf("offered for %v = %v, want no %v, the Bird", former, offered, bird)
		}
	}
}

// TestRule115_7e_TheOtherTargetAndALaterOneOfTheEarlierInstanceAreNotLeftOneCreature checks 115.7e: the Ox the first target of a copy was has died, and it isn't
// offered the Yak of the "other" one, which would then have only the Elk, as would the second.
func TestRule115_7e_TheOtherTargetAndALaterOneOfTheEarlierInstanceAreNotLeftOneCreature(t *testing.T) {
	t.Parallel()

	creature := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	zapThree := instant("Zap Three", model.OnTwo(model.Exactly(2, creature), model.Other(model.UpTo(1, creature)), func(model.Ctx, []model.ObjectID, []model.ObjectID) {}))
	var dying model.ObjectID
	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapThree, copyAnew(func(ctx model.Ctx) { ctx.Destroy(dying) }))
	ox, elk, yak := ids[0], ids[1], ids[2]
	dying = ox

	mustCastWith(t, g, 0, "Zap Three", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ox), model.TargetObject(elk)}, {model.TargetObject(yak)}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if want := map[model.ObjectID][]model.ObjectID{elk: {elk, yak}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// TestRule115_7e_AnEarlierTargetOfACopyMayShiftForTheOtherOne checks 115.7e: the first target of a copy may take the flyer the "other" one is, as that one
// can take the flyer the second is, which then changes.
func TestRule115_7e_AnEarlierTargetOfACopyMayShiftForTheOtherOne(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	flyer := creature
	flyer.Keywords = model.NewKeywordSet(model.KeywordFlying)
	zapThree := instant("Zap Three", model.OnTwo(model.Exactly(2, model.AsRecipient(model.TargetPermanent(creature))), model.Other(model.UpTo(1, model.AsRecipient(model.TargetPermanent(flyer)))),
		func(ctx model.Ctx, two, one []model.Recipient) {
			ctx.Damage(ctx.Source(), 1, two...)
			ctx.Damage(ctx.Source(), 2, one...)
		}))
	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Bird", model.KeywordFlying), sturdy("Bat", model.KeywordFlying), sturdy("Yak")},
		zapThree, copyAnew(func(model.Ctx) {}))
	ox, bird, bat := ids[0], ids[1], ids[2]
	r.to[ox] = bat

	mustCastWith(t, g, 0, "Zap Three", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ox), model.TargetObject(bird)}, {model.TargetObject(bat)}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	// The copy deals 1 to the Bat and, the first the second was offered, to the Ox, and 2 to the Bird, the only flyer left.
	if got, want := damages(g, ids), []int{2, 3, 3, 0}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v; offered %v", got, want, r.offered)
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
