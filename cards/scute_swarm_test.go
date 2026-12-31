package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestScuteSwarmCopiesItselfAtSixLands checks "Landfall — Whenever a land you control enters, create a 1/1 green Insect creature token. If you control six or more lands,
// create a token that's a copy of this creature instead.".
func TestScuteSwarmCopiesItselfAtSixLands(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name  string
		lands int
		want  string
	}{
		{"FiveLands", 4, "Insect Token"},
		{"SixLands", 5, "Scute Swarm"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			start := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
				Battlefield: []engine.Permanent{{Card: "Scute Swarm"}},
			}
			for range tt.lands {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Island"})
			}
			g := mustGameAt(t, start)
			if got := landsPlayedThisTurn(g); got != 1 {
				t.Fatalf("landsPlayedThisTurn() = %d, want 1", got)
			}
			mustResolveStack(t, g)

			permanents := names(g, g.Permanents(0))
			if got := permanents[len(permanents)-1]; got != tt.want || !slices.Contains(permanents, "Forest") {
				t.Errorf("Permanents(0) = %q, want a %s last", permanents, tt.want)
			}
		})
	}
}
