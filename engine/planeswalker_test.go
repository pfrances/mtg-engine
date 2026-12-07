package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	teferi = "Teferi, Time Raveler"
	vraska = "Vraska, Betrayal's Sting"
	jace   = "Jace Beleren"
)

// Loyalty abilities of Vraska, Betrayal's Sting by index, in the order they are printed.
const (
	vraskaZero      = 0
	vraskaMinusNine = 1
)

// jaceBeleren is Jace Beleren, which a test puts in the catalog: a planeswalker whose loyalty abilities put counters on it and remove them.
//
// +2: Each player draws a card.
// −1: Target player draws a card.
// −10: Target player mills twenty cards.
func jaceBeleren() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: jace, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 2}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes: model.ListOf("Jace"), Loyalty: 3,
		Activated: []model.ActivatedAbility{
			model.LoyaltyAbility(2, model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.Players()...) })),
			model.LoyaltyAbility(-1, model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) { ctx.Draw(1, players...) })),
			model.LoyaltyAbility(-10, model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) { ctx.Mill(20, players...) })),
		},
	})
}

// Loyalty abilities of Jace Beleren by index.
const (
	jacePlusTwo   = 0
	jaceMinusOne  = 1
	jaceMinusTen  = 2
	libraryCards  = 5
	jaceLoyalty   = 3
	vraskaLoyalty = 6
)

// newPlayer1Game starts player 1's turn, in their precombat main phase, in a four-player game whose players choose with the chooser (nil is DefaultChooser) and whose catalog
// holds the cards of package cards and the test's own: the player a test makes act is never always player 0.
func newPlayer1Game(t *testing.T, chooser engine.Chooser, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 4), Chooser: chooser, Catalog: mustCatalog(t, own...)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if got := g.ActivePlayer(); got != 1 {
		t.Fatalf("ActivePlayer() = %d, want 1", got)
	}
	return g
}

// resolveStack has every player pass priority until the stack is empty.
func resolveStack(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 10 {
		if len(g.Stack()) == 0 {
			return
		}
		passAll(g)
	}
	t.Fatalf("Stack() = %v, want it resolved", g.Stack())
}

// castWalker has player p cast the planeswalker from their hand with the mana and lets it resolve, and returns it.
func castWalker(t *testing.T, g *engine.Game, p engine.PlayerID, name string, mana ...engine.Color) engine.ObjectID {
	t.Helper()

	mustCastWith(t, g, p, name, engine.CastChoices{}, mana...)
	resolveStack(t, g)
	for _, id := range g.Permanents(p) {
		if g.Name(id) == name {
			return id
		}
	}
	t.Fatalf("Permanents(%d) = %q, want %s", p, permanentNames(g, p), name)
	return 0
}

// castTeferi has player p cast Teferi, Time Raveler with {1}{W}{U} and lets it resolve, and returns the planeswalker.
func castTeferi(t *testing.T, g *engine.Game, p engine.PlayerID) engine.ObjectID {
	t.Helper()

	return castWalker(t, g, p, teferi, engine.ColorColorless, engine.ColorWhite, engine.ColorBlue)
}

// TestRule306_5b_PlaneswalkerEntersWithLoyaltyCountersEqualToItsPrintedLoyalty checks 306.5b, 306.5c, 209.1: Teferi, Time Raveler, printed with loyalty 4, enters the battlefield
// with four loyalty counters, which are its loyalty.
func TestRule306_5b_PlaneswalkerEntersWithLoyaltyCountersEqualToItsPrintedLoyalty(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil)

	walker := castTeferi(t, g, 1)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 4 {
		t.Errorf("loyalty counters on Teferi = %d, want 4", got)
	}
}
