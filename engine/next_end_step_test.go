package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule500_4_AnEffectUntilYourNextEndStepExpiresAsItBegins checks 500.4: the end step under way as the effect is created isn't the next one, and the end step
// of another player isn't yours.
func TestRule500_4_AnEffectUntilYourNextEndStepExpiresAsItBegins(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		step model.Step
		// expiry is the turn whose end step is the first not to have the effect.
		expiry int
	}{
		{name: "created_in_the_main_phase", step: model.StepPrecombatMain, expiry: 3},
		{name: "created_in_your_end_step", step: model.StepEnd, expiry: 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, bears := mustGiveFlyingUntilYourNextEndStep(t, tc.step, 2)

			for turn := 3; turn <= tc.expiry; turn++ {
				mustPassUntil(t, g, turn, model.StepEnd)
				if got, want := flies(g, bears), turn < tc.expiry; got != want {
					t.Errorf("Flying in the end step of turn %d = %t, want %t", turn, got, want)
				}
			}
		})
	}
}

// TestRule800_4m_AnEffectUntilAnEndStepOfAPlayerWhoLeftExpiresAsTheirTurnWouldHaveBegun checks 800.4m.
func TestRule800_4m_AnEffectUntilAnEndStepOfAPlayerWhoLeftExpiresAsTheirTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	g, bears := mustGiveFlyingUntilYourNextEndStep(t, model.StepEnd, 3)
	if err := g.Concede(0); err != nil {
		t.Fatalf("Concede(0) returned unexpected error: %v", err)
	}

	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	if !flies(g, bears) {
		t.Errorf("Flying on turn 4 = false, want true: player 0's turn wouldn't have begun yet")
	}
	mustPassUntil(t, g, 6, model.StepPrecombatMain)
	if flies(g, bears) {
		t.Errorf("Flying on turn 6 = true, want false")
	}
}

// mustGiveFlyingUntilYourNextEndStep has player 0 give player 1's Grizzly Bears flying until player 0's next end step, in that step of turn 3.
func mustGiveFlyingUntilYourNextEndStep(t *testing.T, step model.Step, players int) (*engine.Game, model.ObjectID) {
	t.Helper()

	var bears model.ObjectID
	wings := instant("Wings", model.Do(func(ctx model.Ctx) {
		ctx.Create(model.UntilYourNextEndStep, model.Continuous{Objects: model.TheseObjects{bears},
			Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}}})
	}))
	cfg, _ := testConfig(t, wings)
	s := startAt(step, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})
	library := slices.Repeat([]string{"Island"}, 6)
	s.Players = slices.Repeat([]engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}}, players)
	g := mustStartAt(t, cfg, s)
	bears = g.Permanents(1)[0]
	mustCastWith(t, g, 0, "Wings", engine.CastChoices{})
	resolveStack(t, g)
	return g, bears
}

func flies(g *engine.Game, id model.ObjectID) bool {
	o, _ := g.Object(id)
	return o.Keywords.Has(model.KeywordFlying)
}
