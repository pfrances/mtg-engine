package engine_test

// Targets for each opponent that are permanents, as a copy gets new ones and as an amount is divided among them (115.3, 601.2c-d).

import (
	"maps"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// eachOpponentsCreature is "for each opponent, up to one target creature that player controls".
func eachOpponentsCreature() model.Targets[model.ObjectID] {
	return model.UpToOneForEachOpponent(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}))
}

// threeWithACreatureEach is a game of three in player 0's main phase, players 1 and 2 with an Ox and an Elk.
func threeWithACreatureEach(t *testing.T, chooser engine.Chooser, cards ...*model.OracleCard) (g *engine.Game, ox, elk model.ObjectID) {
	t.Helper()

	decks := make([]engine.Deck, 3)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g = mustNewGameFrom(t, engine.Config{Catalog: mustCatalog(t, append(cards, sturdy("Ox"), sturdy("Elk"))...), Chooser: chooser}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g, engine.PutOntoBattlefield(g, 1, "Ox"), engine.PutOntoBattlefield(g, 2, "Elk")
}

// TestRule115_3_ACopysNewTargetsForEachOpponentAreNeverOnePermanentTwice checks 115.3 and 115.7d: a kept target that changed controllers is not offered again.
func TestRule115_3_ACopysNewTargetsForEachOpponentAreNeverOnePermanentTwice(t *testing.T) {
	t.Parallel()

	zapEach := instant("Zap Each", model.On(eachOpponentsCreature(), func(model.Ctx, []model.ObjectID) {}))
	seize := instant("Seize", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(ids), Mods: []model.Mod{model.GainControl{}}})
	}))
	var ox model.ObjectID
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionTarget { // the new targets: the Ox whenever it is offered besides the target kept
			return nil
		}
		return []int{max(0, slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Object == ox }))}
	}}
	g, x, elk := threeWithACreatureEach(t, chooser, zapEach, seize, copyAnew(func(model.Ctx) {}))
	ox = x

	mustCastWith(t, g, 0, "Zap Each", engine.CastChoices{Targets: [][]model.Target{{{Object: ox, Player: 1}, {Object: elk, Player: 2}}}})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustPass(t, g, 0)
	mustPass(t, g, 1)
	mustCastWith(t, g, 2, "Seize", engine.CastChoices{Targets: oneEach(model.TargetObject(ox))})
	passRound(t, g) // Seize resolves
	passRound(t, g) // Copy Anew resolves

	copied := g.Stack()[len(g.Stack())-1]
	want := []model.Target{{Object: ox, Player: 1}, {Object: elk, Player: 2}}
	if got := g.Targets(copied); len(g.Stack()) != 2 || !slices.Equal(got, want) {
		t.Errorf("targets of the copy = %v, %d objects on the stack, want %v and 2", got, len(g.Stack()), want)
	}
}

// TestRule115_3_ACopysNewTargetForAnOpponentLeavesNoOtherOnlyAKeptPermanent checks 115.3, 115.7d-e: the Elk a copy may keep for player 2 is now player 1's only
// creature, and the Ox and the Yak, the targets for players 1 and 3 of the same division, have died. The first isn't offered player 3's Emu, as the last could then
// only be the Elk again.
func TestRule115_3_ACopysNewTargetForAnOpponentLeavesNoOtherOnlyAKeptPermanent(t *testing.T) {
	t.Parallel()

	var ox, elk, yak, emu model.ObjectID
	spread := instant("Spread", model.OnDivided(3, eachOpponentsCreature(), func(model.Ctx, []model.Share[model.ObjectID]) {}))
	seize := instant("Seize", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(ids), Mods: []model.Mod{model.GainControl{}}})
	}))
	anew := copyAnew(func(ctx model.Ctx) { ctx.Destroy(ox, yak) })
	r := retargeting{offered: map[model.ObjectID][]model.ObjectID{}}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	catalog := mustCatalog(t, spread, seize, anew, sturdy("Ox"), sturdy("Elk"), sturdy("Yak"), sturdy("Emu"))
	g := mustNewGameFrom(t, engine.Config{Catalog: catalog, Chooser: r}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	ox, elk, yak = engine.PutOntoBattlefield(g, 1, "Ox"), engine.PutOntoBattlefield(g, 2, "Elk"), engine.PutOntoBattlefield(g, 3, "Yak")
	emu = engine.PutOntoBattlefield(g, 3, "Emu")

	// The Emu is there for player 3 as the copy is retargeted, not yet a target.
	mustCastWith(t, g, 0, "Spread", engine.CastChoices{
		Targets:  [][]model.Target{{{Object: ox, Player: 1}, {Object: elk, Player: 2}, {Object: yak, Player: 3}}},
		Division: [][]int{{1, 1, 1}},
	})
	mustCastWith(t, g, 0, "Copy Anew", engine.CastChoices{Targets: oneEach(model.TargetObject(g.Stack()[0]))})
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Seize", engine.CastChoices{Targets: oneEach(model.TargetObject(elk))})
	passRound(t, g) // Seize resolves
	passRound(t, g) // Copy Anew resolves

	if want := map[model.ObjectID][]model.ObjectID{yak: {yak, emu}}; !maps.EqualFunc(r.offered, want, slices.Equal) {
		t.Errorf("offered = %v, want %v", r.offered, want)
	}
}

// TestRule601_2d_AnAmountIsDividedAmongAPermanentOfEachOpponent checks 601.2c-d: each permanent gets the part announced for it.
func TestRule601_2d_AnAmountIsDividedAmongAPermanentOfEachOpponent(t *testing.T) {
	t.Parallel()

	spread := instant("Spread", model.OnDivided(3, eachOpponentsCreature(), func(ctx model.Ctx, shares []model.Share[model.ObjectID]) {
		for _, s := range shares {
			ctx.Damage(ctx.Source(), s.Amount, model.RecipientObject(s.To))
		}
	}))
	g, ox, elk := threeWithACreatureEach(t, divides([]int{0, 1}, 2, 1), spread)
	card := engine.PutInHand(g, 0, "Spread")[0]

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, card, func(a engine.Action) bool { return a.Way.Form == model.FormNormal }))
	passAll(t, g)

	if got := [2]int{g.Damage(ox), g.Damage(elk)}; got != [2]int{2, 1} {
		t.Errorf("damage = %v, want [2 1]", got)
	}
}
