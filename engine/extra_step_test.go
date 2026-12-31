package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule500_9_AddedStepsComeDirectlyAfterTheStepTheMostRecentFirst checks 500.9 and 500.10a: of two steps added after a step, the one added last comes first,
// and a player gets no step in another player's turn.
func TestRule500_9_AddedStepsComeDirectlyAfterTheStepTheMostRecentFirst(t *testing.T) {
	t.Parallel()

	main := []model.Step{model.StepPrecombatMain}
	rest := []model.Step{model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat, model.StepPostcombatMain, model.StepEnd}
	for _, tc := range []struct {
		name   string
		adders []string
		want   []model.Step
	}{
		{
			name: "two_effects", adders: []string{"Upkeep Adder", "Draw Adder"},
			want: slices.Concat(main, []model.Step{model.StepDraw, model.StepUpkeep}, rest),
		},
		{
			name: "another_players_turn", adders: []string{"Opponents Adder"},
			want: slices.Concat(main, rest),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t,
				stepAdder("Upkeep Adder", 0, model.StepUpkeep),
				stepAdder("Draw Adder", 0, model.StepDraw),
				stepAdder("Opponents Adder", 1, model.StepUpkeep),
			)}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
				},
				Battlefield: []engine.Permanent{{Card: "Upkeep Adder"}, {Card: "Draw Adder"}, {Card: "Opponents Adder"}},
			})
			for _, name := range tc.adders {
				mustActivate(t, g, mustPermanentNamed(t, g, name))
				mustResolveStack(t, g)
			}
			got := mustStepsToTheNextTurn(t, g)

			if !slices.Equal(got, tc.want) {
				t.Errorf("steps to the next turn = %v, want %v", got, tc.want)
			}
		})
	}
}

// stepAdder is an artifact whose ability, "{T}: [Player] gets an additional step after this step.", gives the player the step.
// No printed card adds a draw step, or gives a player other than the active one a step, so the test builds its own.
func stepAdder(name string, player model.PlayerID, step model.Step) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:   name,
		Types:  model.NewTypeSet(model.CardTypeArtifact),
		Oracle: "{T}: A player gets an additional step after this step.",
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(func(ctx model.Ctx) { ctx.AddStep(player, step) })},
		},
	})
}
