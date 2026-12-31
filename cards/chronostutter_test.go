package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestChronostutterPutsTheCreatureSecondFromTheTop checks "Put target creature into its owner's library second from the top.",
// and that a library with no card gets it on the bottom (401.7).
func TestChronostutterPutsTheCreatureSecondFromTheTop(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		library []string // the owner's, bottom first
		want    []string
	}{
		{name: "under_the_top_card", library: []string{"Forest", "Swamp", "Mountain"}, want: []string{"Forest", "Swamp", "Grizzly Bears", "Mountain"}},
		{name: "into_an_empty_library", want: []string{"Grizzly Bears"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Chronostutter"}}, {Life: 20, Library: engine.NewLibrary(tc.library...)}},
				Battlefield: append(slices.Repeat([]engine.Permanent{{Card: "Island"}}, 6), engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}),
			})
			bears := g.Permanents(1)[0]

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
				t.Fatalf("CastSpell(0, Chronostutter) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Library(1)); !slices.Equal(got, tc.want) {
				t.Errorf("Library(1), bottom first = %q, want %q", got, tc.want)
			}
		})
	}
}
