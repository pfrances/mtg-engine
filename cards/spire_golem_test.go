package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestSpireGolemHasAffinityForIslands checks "Affinity for Islands (This spell costs {1} less to cast for each Island you control.)": {6}, with three Islands among
// three lands, and not with an opponent's for one of them.
func TestSpireGolemHasAffinityForIslands(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		permanents []engine.Permanent
		cast       bool
	}{
		{name: "three Islands", permanents: lands("Island", 3), cast: true},
		{name: "two Islands and a Forest", permanents: append(lands("Island", 2), permanentsNamed("Forest")...), cast: false},
		{name: "the third an opponent's", permanents: append(append(lands("Island", 2), permanentsNamed("Forest")...), theirs("Island")...), cast: false},
	} {
		g := mustGameAt(t, mainPhase([]string{"Spire Golem"}, test.permanents...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != test.cast {
			t.Errorf("%s: CastSpell(0, Spire Golem) returned error %v, want a cast spell: %t", test.name, err, test.cast)
		}
	}
}
