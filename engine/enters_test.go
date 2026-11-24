package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_6a_WhenThisEnters checks 603.6a: an ability of a card of the catalog that triggers when its source enters triggers as the spell resolves.
func TestRule603_6a_WhenThisEnters(t *testing.T) {
	t.Parallel()

	herald := testCreature("Herald", model.WheneverThat(model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneBattlefield && e.Object == v.Source()
	}), func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) }))
	g := mustNewGameFrom(t, testConfig(t, herald))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	mustCastWith(t, g, 0, "Herald", engine.CastChoices{})
	passAll(g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(g)
	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
}

// TestRule603_6a_NewcomersSeeEachOtherEnter checks 603.6a, 608.2f: permanents that enter at once are checked for what triggers on the others entering,
// as the permanents already there are.
func TestRule603_6a_NewcomersSeeEachOtherEnter(t *testing.T) {
	t.Parallel()

	greeter := testCreature("Greeter", model.WheneverThat(model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneBattlefield && e.Object != v.Source()
	}), func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) }))
	welcome := model.Sorcery(model.CopiableValues{Name: "Welcome"}, model.NewSpellAbility(func(ctx model.Ctx) { ctx.PutOntoBattlefield(ctx.Hand(ctx.You(), model.ObjectFilter{})...) }))
	g := mustNewGameFrom(t, testConfig(t, greeter, welcome))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutInHand(g, 0, "Greeter", "Greeter")
	lands := len(g.Hand(0)) - 2 // what they drew enters too

	mustCastWith(t, g, 0, "Welcome", engine.CastChoices{})
	passAll(g)

	if got, want := len(g.Stack()), 2*(1+lands); got != want {
		t.Errorf("len(Stack()) = %d, want %d: each Greeter sees the other, and each land, enter", got, want)
	}
}
