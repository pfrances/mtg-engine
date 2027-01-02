package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

func TestRule707_10_ACopyOfASpellHasTheChoicesMadeForItAndIsNotCast(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
	g := mustCopyGame(t, drainX(), copyIt(func(model.Ctx, model.ObjectID) {}), watcher)
	engine.PutOntoBattlefield(g, 0, "Watcher")
	life, own := g.Life(1), g.Life(0)

	mustCastWith(t, g, 0, "Drain", engine.CastChoices{X: 3, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed, model.ColorRed)
	drain := g.Stack()[0] // the Watcher's trigger is above it
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(drain))})
	passAll(t, g)
	mustResolveStack(t, g)

	if got, want := g.Life(1), life-6; got != want {
		t.Errorf("Life(1) = %d, want %d, the spell and its copy draining 3 each", got, want)
	}
	if got, want := g.Life(0), own+2; got != want {
		t.Errorf("Life(0) = %d, want %d, 1 for each of the two spells cast, the copy not being cast", got, want)
	}
}

// TestRule707_10_TheCopyIsItsMakersAndCeasesToExistOnceItLeavesTheStack checks 707.10, 112.2, 704.5e: the player who copies a spell controls and owns the copy, which
// ceases to exist in their graveyard as state-based actions are checked.
func TestRule707_10_TheCopyIsItsMakersAndCeasesToExistOnceItLeavesTheStack(t *testing.T) {
	t.Parallel()

	var made model.Object
	g := mustCopyGame(t, drainX(), copyIt(func(ctx model.Ctx, id model.ObjectID) { made = ctx.Object(id) }))

	drain := mustCastWith(t, g, 0, "Drain", engine.CastChoices{X: 0, Targets: oneEach(model.TargetPlayer(1))})
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(drain))})
	mustResolveStack(t, g)

	if made.Zone != model.ZoneStack || made.Controller != 1 || made.Owner != 1 {
		t.Errorf("the copy = %+v, want one on the stack that player 1 controls and owns", made)
	}
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Copy It"}) {
		t.Errorf("Graveyard(1) = %q, want Copy It alone", got)
	}
}

func TestRule608_2h_ASpellThatHasLeftTheStackIsCopiedAsItLastExisted(t *testing.T) {
	t.Parallel()

	counterThenCopy := instant("Counter Then Copy", model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) {
		ctx.Counter(spells...)
		ctx.CopySpell(spells[0])
	}))
	g := mustCopyGame(t, drainX(), counterThenCopy)
	life := g.Life(1)

	drain := mustCastWith(t, g, 0, "Drain", engine.CastChoices{X: 2, Targets: oneEach(model.TargetPlayer(1))}, model.ColorRed, model.ColorRed)
	mustCastWith(t, g, 0, "Counter Then Copy", engine.CastChoices{Targets: oneEach(model.TargetObject(drain))})
	mustResolveStack(t, g)

	if got, want := g.Life(1), life-2; got != want {
		t.Errorf("Life(1) = %d, want %d, the copy alone draining", got, want)
	}
}

// TestRule707_10_TheEffectsThatCameWithASpellDoNotApplyToItsCopy checks 707.10, 614.1: flashback exiles the spell cast with it, not its copy.
func TestRule707_10_TheEffectsThatCameWithASpellDoNotApplyToItsCopy(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", model.WheneverThat(model.Each(func(_ model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneExile
	}), model.DoThat(func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) })))
	g := mustCopyGame(t, flashbackCard(), copyIt(func(model.Ctx, model.ObjectID) {}), watcher)
	engine.PutOntoBattlefield(g, 0, "Watcher")

	life := g.Life(0)

	twice := mustFlashBack(t, g)
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(twice))})
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d, the flashed back spell alone being exiled", got, want)
	}
}

func TestRule608_3f_ACopyOfAPermanentSpellBecomesAToken(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, testCreature("Recruit"), copyIt(func(model.Ctx, model.ObjectID) {}))

	recruit := mustCastWith(t, g, 0, "Recruit", engine.CastChoices{})
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(recruit))})
	mustResolveStack(t, g)

	var tokens []bool
	for _, id := range g.Permanents(0) {
		tokens = append(tokens, engine.ObjectAsSeen(g, id).Token)
	}
	if want := []bool{true, false}; !slices.Equal(tokens, want) {
		t.Errorf("Permanents(0) being tokens = %v, want %v: the copy resolves first", tokens, want)
	}
}

// TestRule707_10_WhatIsNotASpellIsNotCopiedAsOne checks 707.10: asked to copy a permanent, an ID that is no object's or an ability, an effect makes no copy.
func TestRule707_10_WhatIsNotASpellIsNotCopiedAsOne(t *testing.T) {
	t.Parallel()

	var made []model.ObjectID
	var ofAbility model.ObjectID = -1
	copier := instant("Copy Them", model.Do(func(ctx model.Ctx) {
		permanents := ctx.Permanents(model.ObjectFilter{})
		made = []model.ObjectID{ctx.CopySpell(permanents[0]), ctx.CopySpell(0), ctx.CopySpell(1 << 20)}
	}))
	copyAbility := instant("Copy Ability", model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, abilities []model.ObjectID) {
		ofAbility = ctx.CopySpell(abilities[0])
	}))
	herald := testCreature("Herald", model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.Do(func(model.Ctx) {})))
	g := mustCopyGame(t, testCreature("Recruit"), copier, copyAbility, herald)
	engine.PutOntoBattlefield(g, 0, "Recruit")

	mustCastWith(t, g, 0, "Copy Them", engine.CastChoices{})
	mustResolveStack(t, g)
	engine.PutOntoBattlefield(g, 0, "Herald")
	mustCastWith(t, g, 0, "Recruit", engine.CastChoices{})
	trigger := g.Stack()[1]
	mustCastWith(t, g, 0, "Copy Ability", engine.CastChoices{Targets: oneEach(model.TargetObject(trigger))})
	mustResolveStack(t, g)

	if want := []model.ObjectID{0, 0, 0}; !slices.Equal(made, want) || ofAbility != 0 {
		t.Errorf("CopySpell of a permanent and of no object = %v, of an ability %d, want %v and 0", made, ofAbility, want)
	}
}

// TestRule800_4b_APlayerWhoHasLeftTheGameCopiesNoSpell checks 800.4b, 800.4d: no copy is put on the stack for a player who left as the effect that would make it resolved.
func TestRule800_4b_APlayerWhoHasLeftTheGameCopiesNoSpell(t *testing.T) {
	t.Parallel()

	made := model.ObjectID(-1)
	loseThenCopy := instant("Lose Then Copy", model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) {
		ctx.LoseGame(ctx.You())
		made = ctx.CopySpell(spells[0])
	}))
	cfg, decks := testConfig(t, drainX(), loseThenCopy)
	g := mustNewGameFrom(t, cfg, append(decks, decks[0]))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	drain := mustCastWith(t, g, 0, "Drain", engine.CastChoices{Targets: oneEach(model.TargetPlayer(2))})
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Lose Then Copy", engine.CastChoices{Targets: oneEach(model.TargetObject(drain))})
	passAll(t, g)

	if made != 0 {
		t.Errorf("CopySpell by the player who left = %d, want 0", made)
	}
}

// TestACtxWhoseResolutionIsOverCopiesNoSpell checks what [model.Ctx] promises (#415) of CopySpell while there is a spell to copy.
func TestACtxWhoseResolutionIsOverCopiesNoSpell(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	probe := instant("Probe", model.Do(func(ctx model.Ctx) { kept = ctx }))
	start := startAt(model.StepPrecombatMain)
	start.Players[0].Hand = []string{"Probe"}
	// Unreplayable, so that the Ctx kept is the game's own.
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, probe, drainX()), Unreplayable: true}, start)
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	resolveStack(t, g)
	drain := mustCastWith(t, g, 0, "Drain", engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))})

	if made := kept.CopySpell(drain); made != 0 || len(g.Stack()) != 1 {
		t.Errorf("CopySpell after the resolution = %d, with %d on the stack, want 0 and the spell alone", made, len(g.Stack()))
	}
}

func TestRule115_1_TheTargetsOfACopyBecomeItsTargets(t *testing.T) {
	t.Parallel()

	poke := instant("Poke", model.On(anyPermanent(), func(model.Ctx, []model.ObjectID) {}))
	shy := testCreature("Shy", model.Whenever(model.BecomesTheTargetOf(model.This(), model.A(model.ObjectFilter{})),
		model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
	g := mustCopyGame(t, poke, shy, copyIt(func(model.Ctx, model.ObjectID) {}))
	target := engine.PutOntoBattlefield(g, 0, "Shy")
	life := g.Life(0)

	mustCastWith(t, g, 0, "Poke", engine.CastChoices{Targets: oneEach(model.TargetObject(target))})
	spell := g.Stack()[0] // Shy's trigger is above it
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))})
	passAll(t, g)
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+2; got != want {
		t.Errorf("Life(0) = %d, want %d, 1 as each of the spell and its copy targets Shy", got, want)
	}
}

// TestRule400_7_ATargetOfACopyThatNoLongerExistsDoesNotBecomeItsTarget checks 400.7, 702.26b, 707.10: the copy keeps a target that has left the battlefield or
// phased out, and nothing becomes it.
func TestRule400_7_ATargetOfACopyThatNoLongerExistsDoesNotBecomeItsTarget(t *testing.T) {
	t.Parallel()

	for name, remove := range map[string]func(model.Ctx, []model.ObjectID){
		"destroyed":  func(ctx model.Ctx, ids []model.ObjectID) { ctx.Destroy(ids...) },
		"phased out": func(ctx model.Ctx, ids []model.ObjectID) { ctx.PhaseOut(ids...) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			poke := instant("Poke", model.On(anyPermanent(), func(model.Ctx, []model.ObjectID) {}))
			watcher := testCreature("Watcher", model.Whenever(model.BecomesTheTargetOf(model.A(model.ObjectFilter{}), model.A(model.ObjectFilter{})),
				model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
			g := mustCopyGame(t, poke, instant("Remove", model.On(anyPermanent(), remove)), watcher, copyIt(func(model.Ctx, model.ObjectID) {}), testCreature("Recruit"))
			engine.PutOntoBattlefield(g, 0, "Watcher")
			recruit := engine.PutOntoBattlefield(g, 0, "Recruit")

			mustCastWith(t, g, 0, "Poke", engine.CastChoices{Targets: oneEach(model.TargetObject(recruit))})
			spell := g.Stack()[0] // the Watcher's trigger is above it
			passRound(t, g)
			mustCastWith(t, g, 0, "Remove", engine.CastChoices{Targets: oneEach(model.TargetObject(recruit))})
			passRound(t, g) // the Watcher's trigger for Remove
			passRound(t, g) // Remove
			life := g.Life(0)
			mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))})
			mustResolveStack(t, g)

			if got := g.Life(0); got != life {
				t.Errorf("Life(0) = %d, want %d, nothing becoming the target of the copy", got, life)
			}
		})
	}
}

// TestRule707_10_ACopyOfASplitHalfSpellIsThatHalf checks 707.10, 707.2, 709.3b.
func TestRule707_10_ACopyOfASplitHalfSpellIsThatHalf(t *testing.T) {
	t.Parallel()

	half := func(name string, life int) *model.OracleCard {
		return instant(name, model.Do(func(ctx model.Ctx) { ctx.GainLife(life, ctx.You()) }))
	}
	g := mustCopyGame(t, model.Split(half("Left", 3), half("Right", 5), false), copyIt(func(model.Ctx, model.ObjectID) {}))
	life := g.Life(0)

	right := mustCastWith(t, g, 0, "Left // Right", engine.CastChoices{Way: spellcast.Way{Form: model.FormRightHalf}})
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(right))})
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+10; got != want {
		t.Errorf("Life(0) = %d, want %d, the right half and its copy gaining 5 each", got, want)
	}
}

// drainX is a spell "Target opponent loses X life".
func drainX() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Drain", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, players []model.PlayerID) {
			ctx.LoseLife(ctx.X(), players...)
		})}},
	})
}

// mustCopyGame is a game in player 0's main phase whose catalog has the cards.
func mustCopyGame(t *testing.T, cards ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg, decks := testConfig(t, cards...)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}
