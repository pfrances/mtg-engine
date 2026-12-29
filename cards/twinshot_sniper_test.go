package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTwinshotSniperChannels checks "Channel — {1}{R}, Discard this card: It deals 2 damage to any target.", paid and discarded from the hand.
func TestTwinshotSniperChannels(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Twinshot Sniper"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}},
	})

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 18 {
		t.Errorf("Player(1).Life = %d, want 18", got)
	}
}
