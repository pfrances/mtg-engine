package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRoguesPassageMakesTheTargetCreatureUnblockableThisTurn checks "{4}, {T}: Target creature can't be blocked this turn.".
func TestRoguesPassageMakesTheTargetCreatureUnblockableThisTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Rogue's Passage"},
			{Card: "Grizzly Bears"},
			{Card: "Hill Giant"},
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
			{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	})
	permanents := g.Permanents(0)
	passage, bears, attackingGiant, giant := permanents[0], permanents[1], permanents[2], g.Permanents(1)[0]

	if err := g.ActivateAbility(0, passage, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Rogue's Passage, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: attackingGiant, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: giant, Attacker: bears}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Hill Giant blocking Grizzly Bears) error = %v, want %v", err, engine.ErrCantBlock)
	}
}
