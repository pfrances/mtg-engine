package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const lightningStrike = "Lightning Strike"

// lightningStrikeCard is Lightning Strike, which a test puts in the catalog.
//
// Lightning Strike deals 3 damage to any target.
func lightningStrikeCard() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: lightningStrike, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Oracle: "Lightning Strike deals 3 damage to any target.",
	}, model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 3, targets...) }))
}

// TestRule120_3c_DamageDealtToAPlaneswalkerRemovesThatManyLoyaltyCounters checks 120.3c, 120.3a: player 0's Lightning Strike deals 3 damage to the Jace Beleren player 1 controls,
// which has five loyalty counters and so keeps two; it doesn't make player 1 lose life, as damage dealt to a planeswalker isn't dealt to its controller.
func TestRule120_3c_DamageDealtToAPlaneswalkerRemovesThatManyLoyaltyCounters(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, jaceBeleren(), lightningStrikeCard())
	walker := putWalker(g, 1, jace, 5)

	mustCastWith(t, g, 0, lightningStrike, engine.CastChoices{Targets: oneEach(engine.TargetObject(walker))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 2 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 2", got)
	}
	for p, want := range []int{40, 40, 40, 40} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

const animatedWalker = "Animated Walker"

// animatedWalkerCard is Animated Walker, which a test puts in the catalog: a planeswalker that is a 4/4 creature in addition.
//
// Animated Walker is a creature in addition to its other types and has base power and toughness 4/4.
func animatedWalkerCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: animatedWalker, ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types: model.NewTypeSet(model.CardTypePlaneswalker), Loyalty: 5,
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects:  func(v model.View, o model.Object) bool { return o.ID == v.Source() },
			AddTypes: model.NewTypeSet(model.CardTypeCreature),
			SetPT:    func(model.View, model.Object) model.PT { return model.PT{Power: 4, Toughness: 4} },
		}}},
	})
}

// TestRule120_3c_DamageDealtToACreaturePlaneswalkerRemovesLoyaltyCountersAndIsMarkedOnIt checks 120.3c, 120.3e: player 0's Lightning Strike deals 3 damage to the Animated Walker player 1
// controls, a 4/4 creature with five loyalty counters: it loses three of them, and 3 damage is marked on it, which doesn't destroy it.
func TestRule120_3c_DamageDealtToACreaturePlaneswalkerRemovesLoyaltyCountersAndIsMarkedOnIt(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, animatedWalkerCard(), lightningStrikeCard())
	walker := putWalker(g, 1, animatedWalker, 5)

	mustCastWith(t, g, 0, lightningStrike, engine.CastChoices{Targets: oneEach(engine.TargetObject(walker))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 2 {
		t.Errorf("loyalty counters on Animated Walker = %d, want 2", got)
	}
	if got := g.Damage(walker); got != 3 {
		t.Errorf("damage on Animated Walker = %d, want 3", got)
	}
	if got := permanentNames(g, 1); !slices.Contains(got, animatedWalker) {
		t.Errorf("Permanents(1) = %q, want Animated Walker, which has 3 damage and 2 loyalty counters left", got)
	}
}
