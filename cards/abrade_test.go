package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAbradeDealsThreeDamageToACreatureOrDestroysAnArtifact checks both modes of "Choose one — Abrade deals 3 damage to target creature. Destroy target
// artifact.".
func TestAbradeDealsThreeDamageToACreatureOrDestroysAnArtifact(t *testing.T) {
	t.Parallel()

	tests := []struct {
		target string
		mode   int
	}{
		{target: "Hill Giant", mode: 0},
		{target: "Sol Ring", mode: 1},
	}
	for _, tc := range tests {
		t.Run(tc.target, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Abrade"}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1},
				},
			}
			s.Battlefield = append(s.Battlefield, permanentsNamed("Mountain", "Mountain")...)
			g := mustGameAt(t, s)

			target := mustPermanentNamed(t, g, 1, tc.target).ID
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{tc.mode}, Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got, want := names(g, g.Graveyard(1)), []string{tc.target}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(1) = %q, want %q", got, want)
			}
		})
	}
}
