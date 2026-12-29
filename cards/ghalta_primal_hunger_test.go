package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestGhaltaCostsLessByTheTotalPowerOfYourCreatures checks "This spell costs {X} less to cast, where X is the total power of creatures you control.": not an opponent's.
func TestGhaltaCostsLessByTheTotalPowerOfYourCreatures(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		creature engine.Permanent
		want     bool
	}{
		"yours":         {engine.Permanent{Card: "Gigantosaurus"}, true},
		"an opponent's": {engine.Permanent{Card: "Gigantosaurus", Owner: 1, EnteredUnder: 1}, false},
	} {
		g := mustGameAt(t, mainPhase([]string{"Ghalta, Primal Hunger"}, append(forests(2), c.creature)...))

		if got := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}) == nil; got != c.want {
			t.Errorf("%s: casting Ghalta = %v, want %v", name, got, c.want)
		}
	}
}
