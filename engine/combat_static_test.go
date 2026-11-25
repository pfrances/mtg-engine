package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule613_5_WhatAttacksIsAsItIsNow checks 613.5, 506.4, 508.1k, 511.3 on "attacking creatures get +2/+0": it applies as soon as a creature attacks, and until it has left combat.
func TestRule613_5_WhatAttacksIsAsItIsNow(t *testing.T) {
	t.Parallel()

	attacking := creatures()
	attacking.Where = func(v model.View, o model.Object) bool {
		return slices.ContainsFunc(v.AttackingCreatures(), func(a model.AttackingCreature) bool { return a.Creature == o.ID })
	}
	g := mustStartMain(t, enchantment("Charge", model.Continuously(attacking, model.Gets(2, 0))))
	engine.PutOntoBattlefield(g, 0, "Charge")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	wantPT(t, g, bears, 2, 2)

	mustAttackUnblocked(t, g, engine.Attack{Attacker: bears, Defender: 1})
	wantPT(t, g, bears, 4, 2)
	mustDealCombatDamage(t, g)
	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) = %d, want 36", got)
	}

	mustPassUntil(t, g, 1, engine.StepPostcombatMain)
	wantPT(t, g, bears, 2, 2)
}
