package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule510_2_DamageDealtAtOnceIsOfSourcesAsTheyWere checks 510.2, 120.3f on Skrelv's Hive's corrupted ability ("as long as an opponent has three or more poison counters,
// creatures you control with toxic have lifelink"): the poison counters one creature gives don't have another, which deals damage at the same time, gain lifelink first.
func TestRule510_2_DamageDealtAtOnceIsOfSourcesAsTheyWere(t *testing.T) {
	t.Parallel()

	toxic := creatures()
	toxic.Controller, toxic.Keywords = model.ControllerYou, model.NewKeywordSet(model.KeywordToxic)
	hive := enchantment("Hive", model.Continuously(toxic, model.Has(model.KeywordLifelink)).AsLongAs(func(v model.View) bool { return v.PoisonCounters(v.Opponents()[0]) >= 3 }))
	g := mustStartMain(t, hive, testCreature("Mite", model.Toxic(1)))
	engine.PutOntoBattlefield(g, 0, "Hive")
	first, second := engine.PutOntoBattlefield(g, 0, "Mite"), engine.PutOntoBattlefield(g, 0, "Mite")
	engine.GivePoisonCounters(g, 1, 2)

	mustAttackUnblocked(t, g, engine.Attack{Attacker: first, Defender: 1}, engine.Attack{Attacker: second, Defender: 1})
	mustDealCombatDamage(t, g)

	if life, poison := g.Life(0), g.PoisonCounters(1); life != 40 || poison != 4 {
		t.Errorf("Life(0) = %d, PoisonCounters(1) = %d, want 40 and 4", life, poison)
	}
	wantKeyword(t, g, first, engine.KeywordLifelink, true)
}

// TestRule704_3_WhatDiesIsKnownAsItWasBeforeTheStateBasedActions checks 704.3, 704.5q, 608.2h, 603.10a: state-based actions being a single event, a creature they put into a graveyard
// triggers and is known as it was before any of them, such as the +1/+1 counters they remove, from it or from another that has it have an ability.
func TestRule704_3_WhatDiesIsKnownAsItWasBeforeTheStateBasedActions(t *testing.T) {
	t.Parallel()

	countered := creatures()
	countered.Where = func(_ model.View, o model.Object) bool { return o.Counters[model.CounterKindPlusOnePlusOne] > 0 }
	dies := model.Whenever(model.Dies(model.ObjectFilter{This: true}), func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	withCountered := func(v model.View) bool { return len(v.Permanents(countered)) > 0 }
	tests := map[string]model.StaticAbility{
		"its_own_counters": model.Continuously(countered, model.Has(dies)),
		"of_another":       model.Continuously(model.ObjectFilter{Subtypes: model.ListOf("Elf")}, model.Has(dies)).AsLongAs(withCountered),
	}
	for name, rites := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t, enchantment("Rites", rites))
			engine.PutOntoBattlefield(g, 0, "Rites")
			bears, elf := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
			engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 1)
			engine.PutCounters(g, bears, engine.CounterKindMinusOneMinusOne, 1)
			if name == "its_own_counters" {
				engine.PutCounters(g, bears, engine.CounterKindMinusOneMinusOne, 2)
			} else {
				engine.PutCounters(g, elf, engine.CounterKindMinusOneMinusOne, 1)
			}
			passAll(g)
			passAll(g)

			if got := g.Life(0); got != 41 {
				t.Errorf("Life(0) = %d, want 41", got)
			}
			if got := g.Counters(bears, engine.CounterKindPlusOnePlusOne); name == "its_own_counters" && got != 1 {
				t.Errorf("+1/+1 counters of Grizzly Bears as it died = %d, want 1", got)
			}
		})
	}
}

// TestRule608_2h_WhatAnEffectCountsIsDeterminedBeforeItApplies checks 608.2h, 611.2d on "each creature gets +X/+0 until end of turn, where X is the total power of creatures":
// X is determined once, before the effect changes any power.
func TestRule608_2h_WhatAnEffectCountsIsDeterminedBeforeItApplies(t *testing.T) {
	t.Parallel()

	total := model.GetsForEach(1, 0, func(v model.View, _ model.ObjectID) int {
		n := 0
		for _, id := range v.Permanents(creatures()) {
			n += v.Object(id).Power()
		}
		return n
	})
	g := mustStartMain(t, sorcery("Rally", func(ctx model.Ctx) { ctx.Affect(model.DurationEndOfTurn, ctx.Permanents(creatures()), total) }))
	first, second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustResolve(t, g, "Rally")

	wantPT(t, g, first, 6, 2)
	wantPT(t, g, second, 6, 2)
}
