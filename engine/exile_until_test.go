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
	passAll(t, g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Fatalf("Exile() = %q, want the Grizzly Bears", got)
	}

	mustCastWith(t, g, 0, "Test Demolish", engine.CastChoices{Targets: oneEach(model.TargetObject(id))})
	passAll(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Graveyard(0) = %q, want the Grizzly Bears back", got)
	}
	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none", names(g, got))
	}
}

// TestRule610_3_WhatReturnsHasEnteredBeforeTheNextInstruction checks 610.3, 603.6a: the Grizzly Bears that return as a spell destroys Hostage Taker enter
// immediately, so the Soul Warden the spell's next instruction returns to the battlefield doesn't see them enter.
func TestRule610_3_WhatReturnsHasEnteredBeforeTheNextInstruction(t *testing.T) {
	t.Parallel()

	warden := model.Permanent(model.CopiableValues{
		Name: "Soul Warden", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true})),
			model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
	swap := instant("Test Swap", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.Destroy(ids...)
		ctx.PutOntoBattlefield(model.Entering{}, ctx.Graveyard(ctx.You(), model.ObjectFilter{})[:1]...)
	}))
	g := newPlayerGame(t, 0, nil, swap, warden)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Soul Warden")
	engine.PutInHand(g, 0, "Hostage Taker")
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, model.ColorBlue, model.ColorBlack, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // Hostage Taker resolves
	passAll(t, g) // its ability exiles Grizzly Bears
	taker := mustPermanentNamed(t, g, "Hostage Taker")

	mustCastWith(t, g, 0, "Test Swap", engine.CastChoices{Targets: oneEach(model.TargetObject(taker))})
	passAll(t, g)

	mustPermanentNamed(t, g, "Grizzly Bears")
	mustPermanentNamed(t, g, "Soul Warden")
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q though Grizzly Bears returned before Soul Warden entered, want it empty", got)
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
	passRound(t, g)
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
	passAll(t, g)

	wantExile(t, g)
}

// TestRule610_3b_AnOpponentWhoWasTheMonarchAlreadyDoesntCount checks 610.3b.
func TestRule610_3b_AnOpponentWhoWasTheMonarchAlreadyDoesntCount(t *testing.T) {
	t.Parallel()

	g, exile := monarchJailerStart(t)
	mustCrown(t, g, 1)
	exile()
	passRound(t, g)

	wantMonarch(t, g, 1)
	wantExile(t, g, "Grizzly Bears")
}

// palaceJailerStart is player 1's Grizzly Bears, facing player 0's Test Summoner and, in their graveyard, Palace Jailer, with a crown for each player;
// the Summoner puts Palace Jailer onto the battlefield, doing before and after what they are given.
func palaceJailerStart(t *testing.T, before, after func(model.Ctx)) (g *engine.Game, summon func()) {
	t.Helper()

	summoner := model.Permanent(model.CopiableValues{
		Name: "Test Summoner", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) {
			before(ctx)
			ctx.PutOntoBattlefield(model.Entering{}, ctx.Graveyard(ctx.You(), model.ObjectFilter{})...)
			after(ctx)
		})}},
	})
	s := crownStart(2, permanentOfPlayer(0, "Test Summoner"), permanentOfPlayer(1, "Grizzly Bears"))
	s.Players[0].Graveyard = []string{"Palace Jailer"}
	g = mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), summoner)}, s)
	return g, func() {
		t.Helper()

		if err := g.ActivateAbility(0, mustPermanentNamed(t, g, "Test Summoner"), 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, Test Summoner) returned unexpected error: %v", err)
		}
		passAll(t, g)
		passAll(t, g)
		passAll(t, g)
	}
}

func nothingElse(model.Ctx) {}

func crownPlayer1(ctx model.Ctx) { ctx.BecomeMonarch(1) }

// TestRule610_3b_AnOpponentCrownedAfterTheAbilityTriggeredAndBeforeItIsPutOnTheStackCounts checks 610.3b: the effect that had Palace Jailer enter goes on to make an opponent the monarch.
func TestRule610_3b_AnOpponentCrownedAfterTheAbilityTriggeredAndBeforeItIsPutOnTheStackCounts(t *testing.T) {
	t.Parallel()

	g, summon := palaceJailerStart(t, nothingElse, crownPlayer1)
	summon()

	wantExile(t, g)
	if len(g.Stack()) != 0 {
		t.Fatalf("Stack() = %v, want both abilities resolved", g.Stack())
	}
}

// TestRule610_3b_AnOpponentCrownedBeforeTheAbilityTriggeredDoesntCount checks 610.3b: the effect makes the opponent the monarch, then has Palace Jailer enter.
func TestRule610_3b_AnOpponentCrownedBeforeTheAbilityTriggeredDoesntCount(t *testing.T) {
	t.Parallel()

	g, summon := palaceJailerStart(t, crownPlayer1, nothingElse)
	summon()

	wantExile(t, g, "Grizzly Bears")
}

// TestRule610_3b_AnOpponentWhoTakesTheCrownOfALeavingMonarchWhileTheAbilityWaitsCounts checks 610.3b and 726.4: the effect that had Palace Jailer enter
// goes on to deal the monarch lethal damage, so the active player takes the crown as state-based actions are performed.
func TestRule610_3b_AnOpponentWhoTakesTheCrownOfALeavingMonarchWhileTheAbilityWaitsCounts(t *testing.T) {
	t.Parallel()

	summoner := model.Permanent(model.CopiableValues{
		Name: "Test Summoner", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.PutOntoBattlefield(model.Entering{}, ctx.Graveyard(ctx.You(), model.ObjectFilter{})...)
			ctx.Damage(ctx.Source(), 20, model.RecipientPlayers(2)...)
		})}},
	})
	s := crownStart(3, permanentOfPlayer(1, "Test Summoner"), permanentOfPlayer(0, "Grizzly Bears"))
	s.Players[1].Graveyard = []string{"Palace Jailer"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), summoner)}, s)
	mustCrown(t, g, 2)
	mustPassToPlayer(t, g, 1)
	if err := g.ActivateAbility(1, mustPermanentNamed(t, g, "Test Summoner"), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Test Summoner) returned unexpected error: %v", err)
	}
	for range 3 {
		passRound(t, g)
	}

	wantExile(t, g)
	if len(g.Stack()) != 0 {
		t.Fatalf("Stack() = %v, want both abilities resolved", g.Stack())
	}
}

// TestRule610_3b_AnOpponentCrownedJustBeforeTheTriggerEventDoesntCount checks 610.3b where nothing happens between the opponent being crowned and the event the ability triggers on.
func TestRule610_3b_AnOpponentCrownedJustBeforeTheTriggerEventDoesntCount(t *testing.T) {
	t.Parallel()

	jailer := model.Permanent(model.CopiableValues{
		Name: "Test Jailer", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.BecomeMonarch(1)
				ctx.GainLife(1, ctx.You())
			})},
			model.Whenever(model.GainsLife(model.You()), model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, ids []model.ObjectID) {
				ctx.ExileUntilOpponentBecomesMonarch(ids...)
			})),
		},
	})
	s := crownStart(2, permanentOfPlayer(0, "Test Jailer"), permanentOfPlayer(1, "Grizzly Bears"))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, crown(), jailer)}, s)
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, "Test Jailer"), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Jailer) returned unexpected error: %v", err)
	}
	passAll(t, g)
	passAll(t, g)

	wantExile(t, g, "Grizzly Bears")
}
