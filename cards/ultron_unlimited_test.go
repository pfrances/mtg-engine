package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUltronConnivesAsHeAttacksAndMakesARobotVillainForOneMana checks "Whenever Ultron attacks, he connives." and "Whenever a creature you control connives, you may
// pay {1}. If you do, create a 2/2 colorless Robot Villain artifact creature token.".
func TestUltronConnivesAsHeAttacksAndMakesARobotVillainForOneMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Grizzly Bears")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Ultron, Unlimited"}, {Card: "Island"}},
	})

	mustAttackWithFirstAndResolve(t, g)

	robot := mustPermanentNamed(t, g, 0, "Robot Villain Token")
	if !robot.Types.Has(model.CardTypeArtifact) || !robot.Subtypes.Has("Robot") || !robot.Subtypes.Has("Villain") || robot.Power != 2 || robot.Toughness != 2 {
		t.Errorf("token = %+v, want a 2/2 Robot Villain artifact creature", robot)
	}
	if got := mustPermanentNamed(t, g, 0, "Ultron, Unlimited").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Ultron = %d, want 1", got)
	}
}

// TestUltronDoesntTriggerAsAnOpponentsCreatureConnives checks "a creature you control".
func TestUltronDoesntTriggerAsAnOpponentsCreatureConnives(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Grizzly Bears")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Kang, Temporal Tyrant"}, {Card: "Ultron, Unlimited", Owner: 1, EnteredUnder: 1}, {Card: "Island", Owner: 1, EnteredUnder: 1},
		},
	})

	mustAttackWithFirstAndResolve(t, g)

	if got := names(g, g.Permanents(1)); slices.Contains(got, "Robot Villain Token") {
		t.Errorf("Permanents(1) = %q, want no Robot Villain Token", got)
	}
}
