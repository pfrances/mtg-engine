package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestClass4TacticalCubeCreatesTwoBorgsWhichItBoostsOnceStationed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Class-4 Tactical Cube"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	})
	mustCastFromHandAndResolve(t, g)
	if got, want := names(g, g.Permanents(0))[4:], []string{"Class-4 Tactical Cube", "Borg Token", "Borg Token"}; !slices.Equal(got, want) {
		t.Errorf("new permanents = %q, want %q", got, want)
	}

	g = mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Class-4 Tactical Cube", Counters: model.CountersOf(model.CounterKindCharge, 7)}, {Card: "Command Subadjunct"}},
	})
	for i, want := range [][2]int{{5, 5}, {3, 2}} {
		o, _ := g.Object(g.Permanents(0)[i])
		if o.Power != want[0] || o.Toughness != want[1] {
			t.Errorf("%s is %d/%d, want %d/%d", o.Name, o.Power, o.Toughness, want[0], want[1])
		}
	}
}
