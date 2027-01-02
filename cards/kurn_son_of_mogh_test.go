package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestKurnDrawsAndLosesAsMuchAsTheOpponentsAttacked(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, battlefrontStart("Kurn, Son of Mogh"))
	mustAttackBoth(t, g)

	if hand, life := len(g.Hand(0)), mustPlayer(t, g, 0).Life; hand != 2 || life != 18 {
		t.Errorf("cards in hand, life = %d, %d, want 2, 18", hand, life)
	}
}

func TestKurnCountsTheOpponentsAttackedInEveryCombatOfTheTurnAndNoEarlierOne(t *testing.T) {
	t.Parallel()

	s := assaultStart(model.StepPrecombatMain)
	s.Players = []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}}
	for p := range s.Players {
		s.Players[p].Library = engine.NewLibrary("Island", "Island", "Island", "Island", "Island", "Island")
	}
	s.Battlefield[len(s.Battlefield)-1].Card = "Kurn, Son of Mogh"
	g := mustGameAt(t, s)
	kurn := g.Permanents(0)[len(g.Permanents(0))-1]
	attack := func(p model.PlayerID) {
		t.Helper()

		mustPassTo(t, g, g.Turn(), model.StepBeginningOfCombat)
		passRound(t, g)
		if err := g.DeclareAttackers(0, []model.Attack{{Attacker: kurn, Defender: p}}); err != nil {
			t.Fatalf("DeclareAttackers(0, Kurn on %d) returned unexpected error: %v", p, err)
		}
		mustResolveStack(t, g)
	}
	attack(1) // one opponent: 1 card, 1 life
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustActivateAssault(t, g)
	attack(2) // two this turn: 2 cards, 2 life
	if hand, life := len(g.Hand(0)), mustPlayer(t, g, 0).Life; hand != 3 || life != 17 {
		t.Errorf("cards in hand, life after the second combat = %d, %d, want 3, 17", hand, life)
	}
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	before := len(g.Hand(0))
	attack(1) // one this turn

	if drawn, life := len(g.Hand(0))-before, mustPlayer(t, g, 0).Life; drawn != 1 || life != 16 {
		t.Errorf("cards drawn, life in the next turn = %d, %d, want 1, 16", drawn, life)
	}
}

func TestKurnCountsAnAttackedOpponentWhoHasLeft(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, battlefrontStart("Kurn, Son of Mogh"))
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	passRound(t, g)
	creatures := g.Permanents(0)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: creatures[0], Defender: 1}, {Attacker: creatures[1], Defender: 2}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	if err := g.Concede(2); err != nil {
		t.Fatalf("Concede(2) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if hand, life := len(g.Hand(0)), mustPlayer(t, g, 0).Life; hand != 2 || life != 18 {
		t.Errorf("cards in hand, life = %d, %d, want 2, 18", hand, life)
	}
}
