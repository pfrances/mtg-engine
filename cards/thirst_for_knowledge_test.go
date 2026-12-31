package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestThirstForKnowledgeDiscardsOneArtifactCardOrTwoCards(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		library   []string
		graveyard int
	}{
		{name: "draws two artifacts after a land", library: []string{"Sol Ring", "Eon Hub", "Plains"}, graveyard: 2},
		{name: "draws no artifact", library: []string{"Plains", "Plains", "Plains"}, graveyard: 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Thirst for Knowledge"}, Library: engine.NewLibrary(tt.library...)}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
			})
			mustCastFromHandAndResolve(t, g)

			// The spell itself is in the graveyard too.
			if got := names(g, g.Graveyard(0)); len(got) != tt.graveyard || slices.Contains(tt.library, "Sol Ring") != (slices.Contains(got, "Sol Ring") || slices.Contains(got, "Eon Hub")) {
				t.Errorf("Graveyard(0) = %q, want %d cards", got, tt.graveyard)
			}
			if got, want := len(g.Hand(0)), 4-tt.graveyard; got != want {
				t.Errorf("len(Hand(0)) = %d, want %d", got, want)
			}
		})
	}
}
