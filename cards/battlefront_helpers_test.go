package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// battlefrontStart is a three-player game in which player 0 has the card and Grizzly Bears, in their precombat main phase, and everyone has cards to draw.
func battlefrontStart(card string) engine.Start {
	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: []engine.Permanent{{Card: card}, {Card: "Grizzly Bears"}}}
	for range 3 {
		s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island", "Island")})
	}
	return s
}

// mustAttackBoth has player 0's first creature attack player 1 and their second player 2, from their precombat main phase, and everything it triggers resolve.
func mustAttackBoth(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepBeginningOfCombat)
	passRound(t, g)
	creatures := g.Permanents(0)
	attacks := []model.Attack{{Attacker: creatures[0], Defender: 1}, {Attacker: creatures[1], Defender: 2}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustResolveStack(t, g)
}
