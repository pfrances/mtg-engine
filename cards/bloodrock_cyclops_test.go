package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestBloodrockCyclopsAttacksEachCombatIfAble(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Bloodrock Cyclops"}},
	})
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat

	if err := g.DeclareAttackers(0, nil); !errors.Is(err, engine.ErrUnobeyedRequirement) {
		t.Errorf("DeclareAttackers(0, nothing) = %v, want ErrUnobeyedRequirement", err)
	}
}
