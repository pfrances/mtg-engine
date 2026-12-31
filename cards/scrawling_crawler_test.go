package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestScrawlingCrawlerHasEachPlayerDrawAndItsControllersOpponentsLoseLife checks "At the beginning of your upkeep, each player draws a card." and "Whenever an opponent
// draws a card, that player loses 1 life.": not at an opponent's upkeep.
func TestScrawlingCrawlerHasEachPlayerDrawAndItsControllersOpponentsLoseLife(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		active model.PlayerID
		hands  []int
		life   []int
	}{
		{active: 0, hands: []int{1, 1, 1}, life: []int{20, 19, 19}},
		{active: 1, hands: []int{0, 0, 0}, life: []int{20, 20, 20}},
	} {
		player := engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest", "Forest")}
		g := mustGameAt(t, engine.Start{
			Turn: 3, Active: test.active, Step: model.StepUntap,
			Players:     []engine.PlayerStart{player, player, player},
			Battlefield: permanentsNamed("Scrawling Crawler"),
		})
		mustPassTo(t, g, 3, model.StepUpkeep)
		mustResolveStack(t, g)

		if got := []int{len(g.Hand(0)), len(g.Hand(1)), len(g.Hand(2))}; !slices.Equal(got, test.hands) {
			t.Errorf("upkeep of player %d: hands = %v, want %v", test.active, got, test.hands)
		}
		if got := lifeOfEach(g); !slices.Equal(got, test.life) {
			t.Errorf("upkeep of player %d: life totals = %v, want %v", test.active, got, test.life)
		}
	}
}
