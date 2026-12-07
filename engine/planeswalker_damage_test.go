package engine_test

import (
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
