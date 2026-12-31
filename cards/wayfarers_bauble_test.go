package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestWayfarersBaubleFetchesATappedBasicLand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Wayfarer's Bauble"}, {Card: "Plains"}, {Card: "Plains"}},
	})
	if err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Wayfarer's Bauble) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	permanents := g.Permanents(0)
	if got, want := names(g, permanents), []string{"Plains", "Plains", "Forest"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if o, _ := g.Object(permanents[2]); !o.Tapped {
		t.Errorf("Forest is untapped, want tapped")
	}
}
