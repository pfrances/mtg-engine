package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule506_4_WhatStopsBeingACreatureIsRemovedFromCombat checks 506.4, 509.1h, 510.1c on an attacker and on the creature blocking another, which an effect of a resolution,
// or the end of one of a static ability, has stop being creatures: neither deals nor is dealt combat damage, even if it is a creature again by then, and what was blocked remains blocked.
func TestRule506_4_WhatStopsBeingACreatureIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	animator := enchantment("Animator", model.Continuously(noncreatureArtifacts(), model.IsAlso(model.NewTypeSet(model.CardTypeCreature)), model.HasBasePT(5, 5)))
	stop := model.Becomes(model.NewTypeSet(model.CardTypeArtifact))
	start, fiveFive := model.IsAlso(model.NewTypeSet(model.CardTypeCreature)), model.HasBasePT(5, 5)
	tests := map[string]func(g *engine.Game, animator engine.ObjectID, animated ...engine.ObjectID){
		"resolution": func(g *engine.Game, _ engine.ObjectID, animated ...engine.ObjectID) {
			for _, id := range animated {
				engine.Affect(g, id, model.DurationEndOfTurn, stop)
			}
		},
		"resolution_and_back": func(g *engine.Game, _ engine.ObjectID, animated ...engine.ObjectID) {
			for _, id := range animated {
				engine.Affect(g, id, model.DurationEndOfTurn, stop)
				engine.Affect(g, id, model.DurationEndOfTurn, start, fiveFive)
			}
		},
		"static_ability_ends_and_back": func(g *engine.Game, animator engine.ObjectID, animated ...engine.ObjectID) {
			engine.ExilePermanent(g, animator)
			for _, id := range animated {
				engine.Affect(g, id, model.DurationEndOfTurn, start, fiveFive)
			}
		},
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartMain(t, animator)
			source := engine.PutOntoBattlefield(g, 0, "Animator")
			ring, bears := engine.PutOntoBattlefield(g, 0, "Sol Ring"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, "Sol Ring")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: ring, Defender: 1}, engine.Attack{Attacker: bears, Defender: 1})
			passAll(g)
			mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: bears})

			change(g, source, ring, blocker)
			passAll(g)

			if got := g.Step(); got != engine.StepCombatDamage {
				t.Fatalf("Step() = %v, want %v", got, engine.StepCombatDamage)
			}
			if got := g.Life(1); got != 40 {
				t.Errorf("Life(1) = %d, want 40", got)
			}
			if !controls(g, 0, bears) || !controls(g, 1, blocker) {
				t.Errorf("permanents = %q and %q, want Grizzly Bears and the Sol Ring that blocked it among them", permanentNames(g, 0), permanentNames(g, 1))
			}
		})
	}
}

// TestRule506_4_WhatStopsBeingACreatureWithoutAnyStaticAbility checks 506.4 in a game none of whose cards has a static ability.
func TestRule506_4_WhatStopsBeingACreatureWithoutAnyStaticAbility(t *testing.T) {
	t.Parallel()

	g := mustStartMain(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustAttackUnblocked(t, g, engine.Attack{Attacker: bears, Defender: 1})
	engine.Affect(g, bears, model.DurationEndOfGame, model.Becomes(model.NewTypeSet(model.CardTypeArtifact), "Treasure"))
	mustDealCombatDamage(t, g)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40", got)
	}
}

// TestRule506_4_WhatStopsBeingACreatureWithoutAnEvent checks 506.4 on a creature that isn't one as long as it has a counter: it is removed from combat as state-based actions are checked,
// though no effect began or ended and no event happened.
func TestRule506_4_WhatStopsBeingACreatureWithoutAnEvent(t *testing.T) {
	t.Parallel()

	this := model.ObjectFilter{This: true}
	frozen := model.Continuously(this, model.Becomes(model.NewTypeSet(model.CardTypeArtifact))).AsLongAs(func(v model.View) bool {
		return v.Object(v.Source()).Counters[model.CounterKindPlusOnePlusOne] > 0
	})
	g := mustStartMain(t, testCreature("Golem", frozen))
	golem := engine.PutOntoBattlefield(g, 0, "Golem")
	mustAttackUnblocked(t, g, engine.Attack{Attacker: golem, Defender: 1})
	engine.PutCounters(g, golem, engine.CounterKindPlusOnePlusOne, 1)
	g.PassPriority()
	engine.PutCounters(g, golem, engine.CounterKindPlusOnePlusOne, -1)
	mustDealCombatDamage(t, g)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40", got)
	}
}
