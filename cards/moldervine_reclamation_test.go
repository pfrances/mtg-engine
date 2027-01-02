package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMoldervineReclamationGainsAndDrawsWhenYourCreatureDies checks "Whenever a creature you control dies, you gain 1 life and draw a card.": not an opponent's.
func TestMoldervineReclamationGainsAndDrawsWhenYourCreatureDies(t *testing.T) {
	t.Parallel()

	for owner, want := range []int{1, 0} {
		s := mainPhase([]string{"Infernal Grasp"}, append(lands("Swamp", 2), engine.Permanent{Card: "Moldervine Reclamation"})...)
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant", Owner: model.PlayerID(owner), EnteredUnder: model.PlayerID(owner)})
		g := mustGameAt(t, s)

		mustCast(t, g, "Infernal Grasp", model.TargetObject(mustPermanentNamed(t, g, model.PlayerID(owner), "Hill Giant").ID))
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != want {
			t.Errorf("when player %d's creature dies, len(Hand(0)) = %d, want %d", owner, got, want)
		}
		if got := mustPlayer(t, g, 0).Life; got != 18+want {
			t.Errorf("when player %d's creature dies, Player(0).Life = %d, want %d", owner, got, 18+want)
		}
	}
}
