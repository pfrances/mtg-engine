package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule603_6a_KnightLuminaryCreatesAWhiteHumanSoldierWhenItEnters checks 603.6a, 111.3: when Knight Luminary enters, its controller creates a 1/1 white Human Soldier creature token.
func TestRule603_6a_KnightLuminaryCreatesAWhiteHumanSoldierWhenItEnters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWarp}}, mana(model.ColorWhite, model.ColorColorless)...)
	mustResolveStack(t, g) // the spell, then its enters trigger

	mine := g.Permanents(0)
	i := slices.IndexFunc(mine, func(id model.ObjectID) bool { return g.Name(id) != "Knight Luminary" })
	if i < 0 {
		t.Fatalf("Permanents(0) = %v, want a token besides Knight Luminary", names(g, mine))
	}
	token := mine[i]
	if g.Power(token) != 1 || g.Toughness(token) != 1 || !engine.HasSubtype(g, token, "Human") || !engine.HasSubtype(g, token, "Soldier") || engine.Colors(g, token) != model.NewColors(model.ColorWhite) {
		t.Errorf("token = %d/%d, Human Soldier %t, colors %b, want a 1/1 white Human Soldier", g.Power(token), g.Toughness(token),
			engine.HasSubtype(g, token, "Human") && engine.HasSubtype(g, token, "Soldier"), engine.Colors(g, token))
	}
}
