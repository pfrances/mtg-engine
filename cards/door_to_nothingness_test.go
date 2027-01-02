package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDoorToNothingnessMakesItsTargetLoseTheGame checks "Target player loses the game" after the Door is sacrificed and ten mana of the five colors.
func TestDoorToNothingnessMakesItsTargetLoseTheGame(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Door to Nothingness"},
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Island"}, {Card: "Island"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Forest"}, {Card: "Forest"},
		},
	})
	door := g.Permanents(0)[0]
	if err := g.ActivateAbility(0, door, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(2)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Door to Nothingness) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if !mustPlayer(t, g, 2).Lost || mustPlayer(t, g, 1).Lost {
		t.Errorf("Player(2).Lost, Player(1).Lost = %t, %t, want true, false", mustPlayer(t, g, 2).Lost, mustPlayer(t, g, 1).Lost)
	}
}
