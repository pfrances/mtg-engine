package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDeepAnalysisHasTargetPlayerDrawTwo checks "Target player draws two cards.".
func TestDeepAnalysisHasTargetPlayerDrawTwo(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Deep Analysis"}, lands("Island", 4)...))

	mustCast(t, g, "Deep Analysis", model.TargetPlayer(0))
	mustResolveStack(t, g)

	if got := handSize(g); got != 2 {
		t.Errorf("player 0 has %d cards in hand, want 2", got)
	}
}

// TestDeepAnalysisFlashbackCostsManaAndThreeLife checks "Flashback—{1}{U}, Pay 3 life." (702.34a): the spell is exiled after it.
func TestDeepAnalysisFlashbackCostsManaAndThreeLife(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, lands("Island", 2)...)
	s.Players[0].Graveyard = []string{"Deep Analysis"}
	g := mustGameAt(t, s)

	mustCastWithFlashback(t, g, "Deep Analysis", engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}})

	if player := mustPlayer(t, g, 0); player.Life != 17 || handSize(g) != 2 || len(g.Graveyard(0)) != 0 {
		t.Errorf("player 0 has %d life, %d cards in hand and %d in the graveyard, want 17, 2 and 0", player.Life, handSize(g), len(g.Graveyard(0)))
	}
}
