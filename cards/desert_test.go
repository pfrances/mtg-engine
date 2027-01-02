package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestDesertDamagesAnAttackingCreatureOnlyDuringTheEndOfCombatStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"},
			{Card: "Desert", Owner: 1, EnteredUnder: 1},
		},
	})
	attacker := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	desert := mustPermanentNamed(t, g, 1, "Desert").ID
	activate := func() error {
		return g.ActivateAbility(1, desert, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(attacker)}}})
	}
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)
	mustPass(t, g, 0)

	if err := activate(); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() in the declare blockers step = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustPass(t, g, 0)
	if err := activate(); err != nil {
		t.Fatalf("ActivateAbility() in the end of combat step returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, _ := g.Object(attacker); got.Damage != 1 {
		t.Errorf("Object(attacker).Damage = %d, want 1", got.Damage)
	}
}
