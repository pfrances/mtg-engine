package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBloodTyrantGrowsFromLifeLostAndPlayersWhoLose checks "each player loses 1 life. Put a +1/+1 counter on this creature for each 1 life lost this way" and
// "Whenever a player loses the game, put five +1/+1 counters on this creature," both of its abilities.
func TestBloodTyrantGrowsFromLifeLostAndPlayersWhoLose(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 1}},
		Battlefield: []engine.Permanent{{Card: "Blood Tyrant"}},
	})

	passRound(t, g) // the upkeep ability, at which player 2 loses
	passRound(t, g) // the ability that triggered as they did

	tyrant, ok := g.Object(g.Permanents(0)[0])
	if got := tyrant.Counters.Of(model.CounterKindPlusOnePlusOne); !ok || got != 8 || mustPlayer(t, g, 0).Life != 19 {
		t.Errorf("+1/+1 counters, Player(0).Life = %d, %d, want 8, 19", got, mustPlayer(t, g, 0).Life)
	}
}
