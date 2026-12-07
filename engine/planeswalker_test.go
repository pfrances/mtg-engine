package engine_test

import (
	"slices"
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
	vraskaMinusTwo  = 1
	vraskaMinusNine = 2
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

// Loyalty abilities of Jace Beleren by index, and the loyalty printed on Jace Beleren and on Vraska, Betrayal's Sting.
const (
	jacePlusTwo   = 0
	jaceMinusOne  = 1
	jaceMinusTen  = 2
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

// TestRule606_4_TeferisMinusThreeReturnsATargetPermanentAndDrawsACard checks 606.4, 606.6: Teferi, Time Raveler's −3, activated by player 1 with the four loyalty counters it entered with, returns the
// Grizzly Bears player 0 controls to its owner's hand and has player 1 draw a card; with no target, which it may have, it still draws. Teferi keeps one loyalty counter.
func TestRule606_4_TeferisMinusThreeReturnsATargetPermanentAndDrawsACard(t *testing.T) {
	t.Parallel()

	for _, withTarget := range []bool{true, false} {
		g := newPlayer1Game(t, nil)
		walker := castTeferi(t, g, 1)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		choices := engine.CastChoices{Targets: [][]engine.Target{{}}} // up to one target: none is chosen
		if withTarget {
			choices.Targets = oneEach(engine.TargetObject(bears))
		}
		handBefore, ownerBefore := len(g.Hand(1)), len(g.Hand(0))

		if err := g.ActivateAbility(1, walker, 0, choices); err != nil {
			t.Fatalf("ActivateAbility(1, Teferi, -3) with a target = %t returned unexpected error: %v", withTarget, err)
		}
		resolveStack(t, g)

		if got := g.Counters(walker, engine.CounterKindLoyalty); got != 1 {
			t.Errorf("loyalty counters on Teferi = %d, want 1", got)
		}
		if got := len(g.Hand(1)); got != handBefore+1 {
			t.Errorf("cards in player 1's hand with a target = %t: %d, want %d", withTarget, got, handBefore+1)
		}
		if got := controls(g, 0, bears); got == withTarget {
			t.Errorf("player 0 controls the Grizzly Bears = %t with a target = %t, want it returned only with one", got, withTarget)
		}
		if got, returned := len(g.Hand(0)), withTarget; (got == ownerBefore+1) != returned {
			t.Errorf("cards in player 0's hand with a target = %t: %d, want %d: the Grizzly Bears is returned only with one", withTarget, got, ownerBefore+btoi(returned))
		}
	}
}

// btoi returns 1 for true and 0 for false.
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestRule704_5i_PlaneswalkerWithZeroLoyaltyIsPutIntoItsOwnersGraveyard checks 704.5i, 108.3: player 1 controls Jace Beleren, which player 0 owns, with one loyalty counter; activating
// its −1 removes it as the cost, so Jace has loyalty 0 and is put into player 0's graveyard, while the ability it activated still resolves.
func TestRule704_5i_PlaneswalkerWithZeroLoyaltyIsPutIntoItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := newPlayer1Game(t, nil, jaceBeleren())
	walker := engine.PutOntoBattlefieldOwnedBy(g, 0, 1, jace)
	engine.PutCounters(g, walker, engine.CounterKindLoyalty, 1)
	handBefore := len(g.Hand(2))

	if err := g.ActivateAbility(1, walker, jaceMinusOne, engine.CastChoices{Targets: oneEach(engine.TargetPlayer(2))}); err != nil {
		t.Fatalf("ActivateAbility(1, Jace Beleren, -1) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := permanentNames(g, 1); slices.Contains(got, jace) {
		t.Errorf("Permanents(1) = %q, want Jace Beleren put into a graveyard with no loyalty", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{jace}) {
		t.Errorf("Graveyard(0) = %q, want Jace Beleren: its owner's", got)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want it empty: Jace is player 0's card", got)
	}
	if got := len(g.Hand(2)); got != handBefore+1 {
		t.Errorf("cards in player 2's hand = %d, want %d: the ability resolved without its planeswalker", got, handBefore+1)
	}
}
