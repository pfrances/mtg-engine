package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// cardsDrawnByAttacking returns how many cards player 0 draws as the permanents of theirs named attack the players named, unblocked, with the card on the battlefield.
func cardsDrawnByAttacking(t *testing.T, card string, attackers []string, defenders []model.PlayerID) int {
	t.Helper()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")}, {Life: 20}, {Life: 20},
		},
		Battlefield: permanentsNamed(append([]string{card}, attackers...)...),
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	var declared []model.Attack
	for i, id := range g.Permanents(0)[1:] {
		declared = append(declared, model.Attack{Attacker: id, Defender: defenders[i]})
	}
	mustDeclareAttackers(t, g, declared...)
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)
	return handSize(g)
}

// theirAttackDrawsNothing checks that player 0 draws nothing as an opponent's artifact creature deals them combat damage, with the card on their battlefield.
func theirAttackDrawsNothing(t *testing.T, card string) {
	t.Helper()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: append(permanentsNamed(card), engine.Permanent{Card: "Silver Myr", Owner: 1, EnteredUnder: 1}),
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: g.Permanents(1)[0], Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Silver Myr) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
