package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule500_8_AddedPhasesComeDirectlyAfterThePhaseTheMostRecentFirst checks 500.8: the phases an effect adds are directly after the phase it is created in, in their order,
// those of the effect created last first.
func TestRule500_8_AddedPhasesComeDirectlyAfterThePhaseTheMostRecentFirst(t *testing.T) {
	t.Parallel()

	beginning := []model.Step{model.StepUpkeep, model.StepDraw} // no player receives priority in the untap step
	combat := []model.Step{model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat}
	rest := []model.Step{model.StepEnd}
	for _, tc := range []struct {
		name  string
		step  model.Step
		cards []string
		want  []model.Step
	}{
		{
			name: "one_effect_of_two_phases", step: model.StepPrecombatMain, cards: []string{"Aggravated Assault"},
			want: slices.Concat([]model.Step{model.StepPrecombatMain}, combat, []model.Step{model.StepPostcombatMain}, combat, []model.Step{model.StepPostcombatMain}, rest),
		},
		{
			// The Sphinx's ability resolves first, and triggers again in the main phase the Assault adds.
			name: "two_effects", step: model.StepPostcombatMain, cards: []string{"Sphinx of the Second Sun", "Aggravated Assault"},
			want: slices.Concat([]model.Step{model.StepPostcombatMain}, combat, []model.Step{model.StepPostcombatMain}, beginning, beginning, rest),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := engine.Start{
				Turn: 3, Step: tc.step,
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
				},
				Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}},
			}
			for _, name := range tc.cards {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: name})
			}
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, aggravatedAssault(), sphinxOfTheSecondSun())}, start)
			mustResolveStack(t, g)
			mustActivateAggravatedAssault(t, g)

			got := mustStepsToTheNextTurn(t, g)

			if !slices.Equal(got, tc.want) {
				t.Errorf("steps to the next turn = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule103_8a_AnAddedDrawStepOfTheFirstTurnHappens checks that the draw step the starting player of a two-player game skips on their first turn is the turn's own,
// not one of a beginning phase an effect adds (103.8a).
func TestRule103_8a_AnAddedDrawStepOfTheFirstTurnHappens(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, sphinxOfTheSecondSun())}, engine.Start{
		Turn: 1, Step: model.StepPostcombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Sphinx of the Second Sun"}},
	})
	mustResolveStack(t, g)

	passRound(t, g) // to the added upkeep
	passRound(t, g) // to the added draw step

	if s, n := g.Step(), len(g.Hand(0)); s != model.StepDraw || n != 1 {
		t.Errorf("step = %v with %d cards in hand, want Draw with 1", s, n)
	}
}

// aggravatedAssault is Aggravated Assault.
func aggravatedAssault() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Aggravated Assault",
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Oracle: "{3}{R}{R}: Untap all creatures you control. After this main phase, there is an additional combat phase followed by an additional main phase. " +
			"Activate only as a sorcery.",
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 2}}},
				SorcerySpeed: true,
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Untap(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()})...)
					ctx.AddPhases(model.PhaseCombat, model.PhasePostcombatMain)
				}),
			},
		},
	})
}

// sphinxOfTheSecondSun is Sphinx of the Second Sun.
func sphinxOfTheSecondSun() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Sphinx of the Second Sun",
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Sphinx"),
		ManaCost:  model.ManaCost{Generic: 6, Symbols: model.Mana{model.ColorBlue: 2}},
		Power:     6,
		Toughness: 6,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nAt the beginning of each of your postcombat main phases, there is an additional beginning phase after this phase.",
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepPostcombatMain), model.Do(func(ctx model.Ctx) { ctx.AddPhases(model.PhaseBeginning) })).Paragraph(2),
		},
	})
}

// mustActivateAggravatedAssault has player 0 activate Aggravated Assault with the mana of their Mountains, and the ability resolve.
func mustActivateAggravatedAssault(t *testing.T, g *engine.Game) {
	t.Helper()

	for _, id := range g.Permanents(0) {
		if g.Name(id) == "Mountain" {
			mustTapForMana(t, g, 0, id)
		}
	}
	mustActivate(t, g, mustPermanentNamed(t, g, "Aggravated Assault"))
	mustResolveStack(t, g)
}

// mustStepsToTheNextTurn has the players pass priority, declaring nothing, until another turn begins, and returns the steps the game stopped in, the one it is in first.
func mustStepsToTheNextTurn(t *testing.T, g *engine.Game) []model.Step {
	t.Helper()

	turn := g.Turn()
	steps := []model.Step{g.Step()}
	for range 100 {
		if p, ok := engine.DeclaringPlayer(g); ok {
			if err := g.DeclareAttackers(p, nil); err != nil {
				t.Fatalf("DeclareAttackers(%d, nil) returned unexpected error: %v", p, err)
			}
		} else {
			mustPass(t, g, g.WaitsOn().Player)
		}
		if g.Turn() != turn {
			return steps
		}
		if s := g.Step(); s != steps[len(steps)-1] {
			steps = append(steps, s)
		}
	}
	t.Fatalf("turn %d did not end, after steps %v", turn, steps)
	return nil
}
