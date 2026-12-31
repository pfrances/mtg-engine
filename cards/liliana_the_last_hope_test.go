package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLilianaTheLastHopeEmblemCreatesZombiesAtYourEndStep checks "−7: You get an emblem with "At the beginning of your end step, create X 2/2 black Zombie creature tokens,
// where X is two plus the number of Zombies you control."": two Zombies at your first end step, none at your opponent's, then four more.
func TestLilianaTheLastHopeEmblemCreatesZombiesAtYourEndStep(t *testing.T) {
	t.Parallel()

	library := []string{"Swamp", "Swamp", "Swamp"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "Liliana, the Last Hope", Counters: model.CountersOf(model.CounterKindLoyalty, 7)}},
	})

	if err := g.ActivateAbility(0, g.Permanents(0)[0], 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, −7) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for _, step := range []struct{ turn, zombies int }{{turn: 3, zombies: 2}, {turn: 4, zombies: 2}, {turn: 5, zombies: 6}} {
		mustPassTo(t, g, step.turn, model.StepEnd)
		mustResolveStack(t, g)
		if got := len(g.Permanents(0)); got != step.zombies {
			t.Errorf("turn %d: player 0 has %q, want %d Zombie tokens", step.turn, names(g, g.Permanents(0)), step.zombies)
		}
	}
}
