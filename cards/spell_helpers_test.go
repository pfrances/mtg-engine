package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// spellStart is a start of player 0's main phase with the spell in their hand and the lands on the battlefield, before the permanents given.
func spellStart(spell string, lands []string, permanents ...engine.Permanent) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{spell}, Library: []string{"Forest", "Island"}}, {Life: 20}},
	}
	for _, land := range lands {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land})
	}
	s.Battlefield = append(s.Battlefield, permanents...)
	return s
}

// opponents is the permanents of the names that player 1 controls.
func opponents(names ...string) []engine.Permanent {
	out := make([]engine.Permanent, len(names))
	for i, name := range names {
		out[i] = engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1}
	}
	return out
}

// mustCastAt has player 0 cast the first card of their hand with the target, and resolves it.
func mustCastAt(t *testing.T, g *engine.Game, target model.ObjectID, modes ...int) {
	t.Helper()

	choices := engine.CastChoices{Modes: modes, Targets: [][]model.Target{{model.TargetObject(target)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, %s, %+v) returned unexpected error: %v", g.Name(g.Hand(0)[0]), choices, err)
	}
	mustResolveStack(t, g)
}
