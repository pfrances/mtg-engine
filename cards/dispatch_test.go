package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestDispatchTapsAndWithMetalcraftExiles(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		artifacts []string
		exiled    []string
	}{
		{name: "two artifacts", artifacts: []string{"Sol Ring", "Eon Hub"}},
		{name: "three artifacts", artifacts: []string{"Sol Ring", "Eon Hub", "Darksteel Myr"}, exiled: []string{"Grizzly Bears"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Dispatch"}}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1}},
			}
			for _, a := range tt.artifacts {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: a})
			}
			g := mustGameAt(t, s)
			bears := g.Permanents(1)[0]
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
				t.Fatalf("CastSpell(0, Dispatch) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Exile()); !slices.Equal(got, tt.exiled) {
				t.Errorf("Exile() = %q, want %q", got, tt.exiled)
			}
			if o, _ := g.Object(bears); tt.exiled == nil && !o.Tapped {
				t.Errorf("Grizzly Bears is untapped, want tapped")
			}
		})
	}
}
