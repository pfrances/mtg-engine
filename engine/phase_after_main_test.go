package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule505_1b_PhasesAddedAfterTheSecondMainPhaseComeAfterIt checks 505.1b and 500.8: the phases are directly after the main phase of the turn an effect names,
// whichever phase it resolves in until that main phase is over, and nothing is added once it is.
func TestRule505_1b_PhasesAddedAfterTheSecondMainPhaseComeAfterIt(t *testing.T) {
	t.Parallel()

	combat := []model.Step{model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat}
	main1, main2, end := []model.Step{model.StepPrecombatMain}, []model.Step{model.StepPostcombatMain}, []model.Step{model.StepEnd}
	added := slices.Concat(combat, main2)
	for _, tc := range []struct {
		name  string
		step  model.Step
		nth   int
		want  []model.Step
		added bool
	}{
		{name: "in_the_upkeep", step: model.StepUpkeep, nth: 2, added: true,
			want: slices.Concat([]model.Step{model.StepUpkeep, model.StepDraw}, main1, combat, main2, added, end)},
		{name: "in_the_first_main_phase", step: model.StepPrecombatMain, nth: 2, added: true,
			want: slices.Concat(main1, combat, main2, added, end)},
		{name: "in_the_combat_phase", step: model.StepBeginningOfCombat, nth: 2, added: true,
			want: slices.Concat(combat, main2, added, end)},
		{name: "in_the_second_main_phase", step: model.StepPostcombatMain, nth: 2, added: true,
			want: slices.Concat(main2, added, end)},
		{name: "after_the_second_main_phase", step: model.StepEnd, nth: 2, want: end},
		{name: "after_the_first_main_phase_in_it", step: model.StepPrecombatMain, nth: 1, added: true,
			want: slices.Concat(main1, added, combat, main2, end)},
		{name: "after_the_first_main_phase_once_it_is_over", step: model.StepBeginningOfCombat, nth: 1,
			want: slices.Concat(combat, main2, end)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got model.AddedPhase
			g := mustStartAt(t, engine.Config{}, startAt(tc.step))
			mustCastFree(t, g, testInstant("Test Adder", func(ctx model.Ctx) {
				got = ctx.AddPhasesAfterMain(tc.nth, model.PhaseCombat, model.PhasePostcombatMain)
			}))

			steps := mustStepsToTheNextTurn(t, g)

			if !slices.Equal(steps, tc.want) {
				t.Errorf("steps to the next turn = %v, want %v", steps, tc.want)
			}
			if (got != 0) != tc.added {
				t.Errorf("AddPhasesAfterMain(%d) = %d, want phases added: %v", tc.nth, got, tc.added)
			}
		})
	}
}

// TestRule506_1_AnAddedCombatPhaseIsToldApart checks that "at the beginning of that combat" is at the beginning of the combat phase an effect added, not of one
// another effect adds in front of it (500.8), and only as it begins.
func TestRule506_1_AnAddedCombatPhaseIsToldApart(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	mustCastFree(t, g, testInstant("Test Adder", func(ctx model.Ctx) {
		combat := ctx.AddPhasesAfterMain(2, model.PhaseCombat, model.PhasePostcombatMain)
		ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.BeginningOfCombatPhase(combat), model.Do(func(ctx model.Ctx) { ctx.LoseLife(1, ctx.You()) })))
	}))
	mustPassUntil(t, g, 3, model.StepPostcombatMain)
	mustCastFree(t, g, testInstant("Test Cutting In", func(ctx model.Ctx) { ctx.AddPhases(model.PhaseCombat) }))

	mustPassUntil(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	if got := g.Life(0); got != 20 {
		t.Fatalf("Life(0) after the beginning of the combat phase added in front = %d, want 20", got)
	}
	mustStepsToTheNextTurn(t, g)

	if got := g.Life(0); got != 19 {
		t.Errorf("Life(0) after the turn = %d, want 19, one trigger at the beginning of that combat", got)
	}
}

// TestRule506_1_EachAddedCombatPhaseIsToldApartFromTheOthers checks that of two effects that each add a combat phase, "at the beginning of that combat" is for each at the beginning of its own.
func TestRule506_1_EachAddedCombatPhaseIsToldApartFromTheOthers(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain))
	for _, life := range []int{1, 2} {
		mustCastFree(t, g, testInstant("Test Adder", func(ctx model.Ctx) {
			combat := ctx.AddPhasesAfterMain(2, model.PhaseCombat, model.PhasePostcombatMain)
			ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.BeginningOfCombatPhase(combat), model.Do(func(ctx model.Ctx) { ctx.LoseLife(life, ctx.You()) })))
		}))
	}
	mustPassUntil(t, g, 3, model.StepPostcombatMain)

	mustPassUntil(t, g, 3, model.StepBeginningOfCombat) // of the phases added last, which come first (500.8)
	mustResolveStack(t, g)

	if got := g.Life(0); got != 18 {
		t.Errorf("Life(0) as the first added combat phase began = %d, want 18, the second effect's trigger alone", got)
	}
}

// TestRule500_8_ThereIsNoThatCombatWhenNoPhaseIsAdded checks that "at the beginning of that combat" never comes when no phase was added.
func TestRule500_8_ThereIsNoThatCombatWhenNoPhaseIsAdded(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepEnd))
	mustCastFree(t, g, testInstant("Test Adder", func(ctx model.Ctx) {
		combat := ctx.AddPhasesAfterMain(2, model.PhaseCombat)
		ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOfCombatPhase(combat), model.Do(func(ctx model.Ctx) { ctx.LoseLife(1, ctx.You()) })))
	}))

	mustPassUntil(t, g, 5, model.StepPostcombatMain)

	if got := g.Life(0); got != 20 {
		t.Errorf("Life(0) after the combat of the next turns = %d, want 20", got)
	}
}

// TestRule505_1b_MainPhasesAreCountedInEachTurn checks 505.1b: the main phases that began are those of the turn under way.
func TestRule505_1b_MainPhasesAreCountedInEachTurn(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPostcombatMain))
	mustPassUntil(t, g, 5, model.StepUpkeep)
	mustCastFree(t, g, testInstant("Test Adder", func(ctx model.Ctx) { ctx.AddPhasesAfterMain(2, model.PhaseCombat) }))

	steps := mustStepsToTheNextTurn(t, g)

	want := []model.Step{model.StepUpkeep, model.StepDraw, model.StepPrecombatMain, model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat,
		model.StepPostcombatMain, model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat, model.StepEnd}
	if !slices.Equal(steps, want) {
		t.Errorf("steps to the next turn = %v, want %v", steps, want)
	}
}
