package engine

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestEveryAbilityOfAnObjectHasItsOwnID checks, over the corpus' games, whose many states of many cards no test's own game would stand for, that the id an [Action] names an ability by is its alone among those of its object (113.2c):
// the key of the layers, which tells instances apart, and the id, which names a face rather than holding it, are one to one within an object.
func TestEveryAbilityOfAnObjectHasItsOwnID(t *testing.T) {
	t.Parallel()

	checked := 0
	for _, s := range mustCorpus(t) {
		g := s.game
		zones := [][]model.ObjectID{g.world.Objects.Battlefield(), g.world.Objects.Stack(), g.Exile()}
		for p := range g.world.Players.Count() {
			zones = append(zones, g.world.Objects.Hand(p), g.world.Objects.Graveyard(p), g.world.Objects.CommandZone(p))
		}
		for _, id := range slices.Concat(zones...) {
			seen := map[model.AbilityID]bool{}
			for _, ab := range g.characteristics(id).Abilities {
				if named := ab.ID(); seen[named] {
					t.Errorf("%s: two abilities of %s are named %+v", s.name, g.Name(id), named)
				} else {
					seen[named] = true
					checked++
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no ability of the corpus' games was checked")
	}
}
