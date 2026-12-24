package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSophinaInvestigatesOnceForEachNontokenAttackingCreature checks "Whenever Sophina attacks, investigate once for each nontoken attacking creature.": of Sophina,
// a Hill Giant and a token one that attack, two are nontoken, and the Grizzly Bears that stay home aren't attacking.
func TestSophinaInvestigatesOnceForEachNontokenAttackingCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepBeginningOfCombat,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Sophina, Spearsage Deserter"}, {Card: "Hill Giant"}, {Card: "Hill Giant", Token: true}, {Card: "Grizzly Bears"},
		},
	})
	attackers := g.Permanents(0)[:3]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	var attacks []engine.Attack
	for _, id := range attackers {
		attacks = append(attacks, engine.Attack{Attacker: id, Defender: 1})
	}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %q) returned unexpected error: %v", names(g, attackers), err)
	}
	mustResolveStack(t, g)

	clues := 0
	for _, name := range names(g, g.Permanents(0)) {
		if name == "Clue Token" {
			clues++
		}
	}
	if clues != 2 {
		t.Errorf("Permanents(0) = %q, want 2 Clue Tokens", names(g, g.Permanents(0)))
	}
}
