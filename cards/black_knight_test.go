package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBlackKnightCantBeTargetedByAWhiteSpell checks "protection from white": Swords to Plowshares has no target but Grizzly Bears.
func TestBlackKnightCantBeTargetedByAWhiteSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Swords to Plowshares"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Black Knight"}, {Card: "Grizzly Bears"}},
	})

	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("targets of Swords to Plowshares = %q, want %q", got, want)
	}
}
