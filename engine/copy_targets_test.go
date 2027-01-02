package engine_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule707_10c_TheControllerOfACopyMayChooseNewLegalTargetsForIt checks 707.10c, 115.7d, 115.3, 702.11b: each target may be left unchanged, or changed into a legal one
// that isn't already a target for that instance of the word "target"; player 0 can't choose the opponent's creature with hexproof.
func TestRule707_10c_TheControllerOfACopyMayChooseNewLegalTargetsForIt(t *testing.T) {
	t.Parallel()

	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapTwo(), copyAnew(func(model.Ctx) {}),
		sturdy("Elusive", model.KeywordHexproof))
	engine.PutOntoBattlefield(g, 1, "Elusive")
	ox, elk, yak := ids[0], ids[1], ids[2]
	r.to[ox] = yak

	mustCastAndCopy(t, g, "Zap Two", []model.ObjectID{ox, elk})

	if got, want := damages(g, ids), []int{1, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v: the copy's first target is changed to the Yak", got, want)
	}
	if want := map[model.ObjectID][]model.ObjectID{ox: {ox, yak}, elk: {elk, ox}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// TestRule707_10c_ATargetLeftUnchangedMayBeIllegal checks 707.10c, 608.2b: a target that has left the battlefield may stay the copy's.
func TestRule707_10c_ATargetLeftUnchangedMayBeIllegal(t *testing.T) {
	t.Parallel()

	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	var gone model.ObjectID
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapTwo(), copyAnew(func(ctx model.Ctx) { ctx.Destroy(gone) }))
	gone = ids[0]

	mustCastAndCopy(t, g, "Zap Two", ids[:2])

	if got, want := damages(g, ids[1:]), []int{2, 0}; !slices.Equal(got, want) {
		t.Errorf("damage of the Elk and the Yak = %v, want %v", got, want)
	}
	if got, want := r.offered[gone], []model.ObjectID{gone, ids[2]}; !slices.Equal(got, want) {
		t.Errorf("offered for the destroyed Ox = %v, want %v", got, want)
	}
}

// TestRule707_10c_NothingIsAskedWithoutAnotherLegalTarget checks 707.10c.
func TestRule707_10c_NothingIsAskedWithoutAnotherLegalTarget(t *testing.T) {
	t.Parallel()

	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk")}, zapTwo(), copyAnew(func(model.Ctx) {}))

	mustCastAndCopy(t, g, "Zap Two", ids)

	if len(r.offered) != 0 {
		t.Errorf("offered = %v, want no choice", r.offered)
	}
}

// TestRule707_10_TheDivisionOfACopyStandsWithItsNewTargets checks 707.10, 115.7f, 115.1: the division isn't made again, and a new target becomes the copy's target.
func TestRule707_10_TheDivisionOfACopyStandsWithItsNewTargets(t *testing.T) {
	t.Parallel()

	split := instant("Split", model.OnDivided(3, model.Exactly(2, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{}))),
		func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) }))
	shy := model.Permanent(model.CopiableValues{Name: "Shy Ox", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 9, Abilities: []model.Ability{
		model.Whenever(model.BecomesTheTargetOf(model.This(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
	}})
	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), shy}, split, copyAnew(func(model.Ctx) {}))
	r.to[ids[0]] = ids[2]
	life := g.Life(0)

	mustCastWith(t, g, 0, "Split", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ids[0]), model.TargetObject(ids[1])}}, Division: [][]int{{2, 1}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if got, want := damages(g, ids), []int{2, 2, 2}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v: the Shy Ox receives the Ox's share of the copy", got, want)
	}
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d, the Shy Ox becoming the target of the copy", got, want)
	}
}

// TestRule115_7e_TwoTargetsThatShareADivisionMayBeSwapped checks 115.7e, 115.7f: each new target takes the share of its place, so the two of a copy may trade theirs.
func TestRule115_7e_TwoTargetsThatShareADivisionMayBeSwapped(t *testing.T) {
	t.Parallel()

	split := instant("Split", model.OnDivided(3, model.Exactly(2, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{}))),
		func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) }))
	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk")}, split, copyAnew(func(model.Ctx) {}))
	r.to[ids[0]] = ids[1]

	mustCastWith(t, g, 0, "Split", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ids[0]), model.TargetObject(ids[1])}}, Division: [][]int{{2, 1}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if got, want := damages(g, ids), []int{3, 3}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v: 2 and 1 from the spell, 1 and 2 from its copy", got, want)
	}
}

// TestRule115_7d_ADeadTargetThatNoneCanReplaceStays checks 115.7d, 115.7e: no creature is spare once one of those that share the division has died,
// so nothing is asked for it and the others may only trade theirs, and this is found at once however many they are.
func TestRule115_7d_ADeadTargetThatNoneCanReplaceStays(t *testing.T) {
	t.Parallel()

	const n = 20
	split := instant("Split", model.OnDivided(n, model.Exactly(n, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{}))),
		func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) }))
	creatures := make([]*model.OracleCard, n)
	for i := range creatures {
		creatures[i] = sturdy(fmt.Sprintf("Ox %d", i))
	}
	var dying model.ObjectID
	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, creatures, split, copyAnew(func(ctx model.Ctx) { ctx.Destroy(dying) }))
	dying = ids[0]
	targets := make([]model.Target, n)
	for i, id := range ids {
		targets[i] = model.TargetObject(id)
	}

	mustCastWith(t, g, 0, "Split", engine.CastChoices{Targets: [][]model.Target{targets}, Division: [][]int{slices.Repeat([]int{1}, n)}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if got, want := damages(g, ids[1:]), slices.Repeat([]int{2}, n-1); !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v", got, want)
	}
	if _, asked := r.offered[ids[0]]; asked || !slices.Equal(r.offered[ids[1]], ids[1:]) {
		t.Errorf("offered = %v, want nothing for the dead %v and %v for %v", r.offered, ids[0], ids[1:], ids[1])
	}
}

// TestRule707_10_ACopyKeepsItsTargetsUnlessNewOnesMayBeChosen checks 707.10, 707.10c: "copy it" alone asks nothing.
func TestRule707_10_ACopyKeepsItsTargetsUnlessNewOnesMayBeChosen(t *testing.T) {
	t.Parallel()

	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, zapTwo(), copyIt(func(model.Ctx, model.ObjectID) {}))

	mustCastWith(t, g, 0, "Zap Two", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ids[0]), model.TargetObject(ids[1])}}})
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	if got, want := damages(g, ids), []int{2, 2, 0}; !slices.Equal(got, want) || len(r.offered) != 0 {
		t.Errorf("damage = %v, offered = %v, want %v and no choice", got, r.offered, want)
	}
}

// TestRule707_10c_EachTargetOfEachModeChosenForACopyMayBeChanged checks 707.10c, 700.2: the targets of each instance of the word "target" of the modes chosen,
// which the copy has, are changed as that instance allows.
func TestRule707_10c_EachTargetOfEachModeChosenForACopyMayBeChanged(t *testing.T) {
	t.Parallel()

	creature := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	zap := func(amount int) func(model.Ctx, []model.ObjectID) {
		return func(ctx model.Ctx, ids []model.ObjectID) {
			ctx.Damage(ctx.Source(), amount, model.RecipientObject(ids[0]))
		}
	}
	menu := instant("Menu", model.Choose(1, 3,
		model.NewMode("Target opponent loses 1 life.", model.On(model.TargetOpponent(), func(ctx model.Ctx, ps []model.PlayerID) { ctx.LoseLife(1, ps...) })),
		model.NewMode("Deals 1 damage to target creature.", model.On(creature, zap(1))),
		model.NewMode("Deals 2 damage to target creature and 3 to target creature.", model.OnTwo(creature, creature, func(ctx model.Ctx, one, other []model.ObjectID) {
			zap(2)(ctx, one)
			zap(3)(ctx, other)
		})),
	))
	r := retargeting{to: map[model.ObjectID]model.ObjectID{}, offered: map[model.ObjectID][]model.ObjectID{}}
	g, ids := mustRetargetingGame(t, r, []*model.OracleCard{sturdy("Ox"), sturdy("Elk"), sturdy("Yak")}, menu, copyAnew(func(model.Ctx) {}))
	ox, elk, yak := ids[0], ids[1], ids[2]
	r.to[ox], r.to[elk], r.to[yak] = yak, ox, elk

	mustCastWith(t, g, 0, "Menu", engine.CastChoices{Modes: []int{1, 2}, Targets: oneEach(model.TargetObject(ox), model.TargetObject(elk), model.TargetObject(yak))})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)

	// The copy deals 1 to the Yak, 2 to the Ox and 3 to the Elk.
	if got, want := damages(g, ids), []int{3, 5, 4}; !slices.Equal(got, want) {
		t.Errorf("damage = %v, want %v", got, want)
	}
}

// TestRule707_10c_ThePlayerWhoCopiesASpellChoosesItsNewTargets checks 707.10c, 112.2.
func TestRule707_10c_ThePlayerWhoCopiesASpellChoosesItsNewTargets(t *testing.T) {
	t.Parallel()

	asked := map[model.PlayerID]bool{}
	cfg, decks := testConfig(t, sturdy("Ox"), sturdy("Elk"), sturdy("Yak"), zapTwo(), copyAnew(func(model.Ctx) {}))
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			asked[c.Player] = true
		}
		return nil
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	ox, elk := engine.PutOntoBattlefield(g, 0, "Ox"), engine.PutOntoBattlefield(g, 0, "Elk")
	engine.PutOntoBattlefield(g, 0, "Yak")

	spell := mustCastWith(t, g, 0, "Zap Two", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(ox), model.TargetObject(elk)}}})
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))})
	mustResolveStack(t, g)

	if want := map[model.PlayerID]bool{1: true}; !maps.Equal(asked, want) {
		t.Errorf("players asked for targets = %v, want %v", asked, want)
	}
}

// retargeting is a Chooser that changes the target of a copy that is a key of to into its value, leaves the others unchanged, and records in offered
// the objects offered for each current target.
type retargeting struct {
	to      map[model.ObjectID]model.ObjectID
	offered map[model.ObjectID][]model.ObjectID
}

func (r retargeting) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	ids := make([]model.ObjectID, len(c.Options))
	for i, o := range c.Options {
		ids[i] = o.Object
	}
	r.offered[ids[0]] = ids
	if id, ok := r.to[ids[0]]; ok {
		return []int{slices.Index(ids, id)}, true
	}
	return []int{0}, true
}

// copyAnew is a spell "Copy target spell. You may choose new targets for the copy", which calls before as it starts to resolve.
func copyAnew(before func(ctx model.Ctx)) *model.OracleCard {
	return instant("Copy Anew", model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) {
		before(ctx)
		ctx.CopySpellWithNewTargets(spells[0])
	}))
}

// sturdy is a creature that survives the damage these tests deal.
func sturdy(name string, keywords ...model.Keyword) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 9, Keywords: model.NewKeywordSet(keywords...)})
}

// zapTwo is a spell "Deals 1 damage to each of two target creatures".
func zapTwo() *model.OracleCard {
	return instant("Zap Two", model.On(model.Exactly(2, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}))),
		func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 1, targets...) }))
}

// mustRetargetingGame is a game in player 0's main phase with the creatures on player 0's battlefield, whose copies are retargeted as r says.
func mustRetargetingGame(t *testing.T, r retargeting, creatures []*model.OracleCard, spells ...*model.OracleCard) (*engine.Game, []model.ObjectID) {
	t.Helper()

	cfg, decks := testConfig(t, append(spells, creatures...)...)
	cfg.Chooser = r
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	ids := make([]model.ObjectID, len(creatures))
	for i, c := range creatures {
		ids[i] = engine.PutOntoBattlefield(g, 0, c.Front().Name)
	}
	return g, ids
}

// mustCastAndCopy casts the spell at the targets and then Copy Anew at it, and resolves both and the copy.
func mustCastAndCopy(t *testing.T, g *engine.Game, spell string, targets []model.ObjectID) {
	t.Helper()

	chosen := make([]model.Target, len(targets))
	for i, id := range targets {
		chosen[i] = model.TargetObject(id)
	}
	mustCastWith(t, g, 0, spell, engine.CastChoices{Targets: [][]model.Target{chosen}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustResolveStack(t, g)
}

func damages(g *engine.Game, ids []model.ObjectID) []int {
	damage := make([]int, len(ids))
	for i, id := range ids {
		o, _ := g.Object(id)
		damage[i] = o.Damage
	}
	return damage
}
