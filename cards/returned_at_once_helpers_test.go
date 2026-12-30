package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// returnsAll chooses every card it may put onto the battlefield, the targets its names are as [targeting] does, and as [engine.DefaultChooser] does otherwise.
type returnsAll struct{ targets targeting }

func (r returnsAll) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionPutOntoBattlefield && len(c.Options) > 0 {
		return []int{0}, true
	}
	return r.targets.Choose(v, c)
}

// mustReturnAtOnce is a game in which player 0 has cast Eerie Ultimatum with the permanents on the battlefield, so that the cards of their graveyard
// have entered it at once, and everything has resolved, its targets being the objects of the names.
func mustReturnAtOnce(t *testing.T, targets targeting, graveyard []string, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	s := mainPhase([]string{"Eerie Ultimatum"}, append(permanentsNamed("Plains", "Plains", "Swamp", "Swamp", "Swamp", "Forest", "Forest"), permanents...)...)
	s.Players[0].Graveyard = graveyard
	g := mustGameChoosingAt(t, returnsAll{targets: targets}, s)
	mustCastFromHandAndResolve(t, g)
	return g
}
