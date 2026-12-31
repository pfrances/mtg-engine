package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGiantSpaceAmoebaShrinksADefenderAndCopiesItself checks "Whenever this creature attacks, target creature defending player controls gets -3/-0 until end of turn, then
// create a token that's a copy of this creature.".
func TestGiantSpaceAmoebaShrinksADefenderAndCopiesItself(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Giant Space Amoeba"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	})
	giant := g.Permanents(1)[0]
	mustAttackWithFirstAndResolve(t, g)

	if o, _ := g.Object(giant); o.Power != 0 || o.Toughness != 3 {
		t.Errorf("Hill Giant is %d/%d, want 0/3", o.Power, o.Toughness)
	}
	got := names(g, g.Permanents(0))
	if want := []string{"Giant Space Amoeba", "Giant Space Amoeba"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}
