package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The added phases are directly after the main phase the ability was activated in (500.8), and the added main phase is a postcombat one even before the turn's own
// combat phase (505.1a).
func TestAggravatedAssaultAddsACombatAndAMainPhaseAfterThisMainPhase(t *testing.T) {
	t.Parallel()

	combat := []model.Step{model.StepBeginningOfCombat, model.StepDeclareAttackers, model.StepEndOfCombat}
	for _, tc := range []struct {
		name string
		step model.Step
		want []model.Step // the steps after the activation
	}{
		{
			name: "first_main_phase", step: model.StepPrecombatMain,
			want: slices.Concat([]model.Step{model.StepPrecombatMain}, combat, []model.Step{model.StepPostcombatMain}, combat, []model.Step{model.StepPostcombatMain, model.StepEnd}),
		},
		{
			name: "second_main_phase", step: model.StepPostcombatMain,
			want: slices.Concat([]model.Step{model.StepPostcombatMain}, combat, []model.Step{model.StepPostcombatMain, model.StepEnd}),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, assaultStart(tc.step))
			mustActivateAssault(t, g)
			got := mustStepsOfTheRestOfTheTurn(t, g)

			if !slices.Equal(got, tc.want) {
				t.Errorf("steps of the rest of the turn = %v, want %v", got, tc.want)
			}
		})
	}
}

// The creature that attacked untaps and attacks again in the added combat phase.
func TestAggravatedAssaultLetsACreatureAttackTwice(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, assaultStart(model.StepPrecombatMain))
	var bears model.ObjectID
	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Name == "Grizzly Bears" {
			bears = id
		}
	}
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustAttack(t, g, bears)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustActivateAssault(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustAttack(t, g, bears)
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got, want := mustPlayer(t, g, 1).Life, 16; got != want {
		t.Errorf("Player(1).Life after two attacks of Grizzly Bears = %d, want %d", got, want)
	}
}

// mustStepsOfTheRestOfTheTurn has the players pass priority, declaring no attacker and no blocker, until the turn ends, and returns the steps the game stopped in, the one it
// is in first.
func mustStepsOfTheRestOfTheTurn(t *testing.T, g *engine.Game) []model.Step {
	t.Helper()

	turn := g.Turn()
	steps := []model.Step{g.Step()}
	for range 200 {
		var err error
		switch q, _ := g.Question(); q.Kind {
		case engine.QuestionKindAttackers:
			err = g.DeclareAttackers(q.Player, nil)
		case engine.QuestionKindBlockers:
			err = g.DeclareBlockers(q.Player, nil)
		case engine.QuestionKindPriority, engine.QuestionKindChoice:
			mustPass(t, g, waitedOn(g))
		}
		if err != nil {
			t.Fatalf("declaring nothing: %v", err)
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

// assaultStart is a start of the step of player 0's turn with Aggravated Assault, mana for one activation and a creature on the battlefield.
func assaultStart(step model.Step) engine.Start {
	return engine.Start{
		Turn: 3, Step: step,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Aggravated Assault"},
			{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"},
			{Card: "Grizzly Bears"},
		},
	}
}

// mustActivateAssault has player 0 tap their Mountains and activate Aggravated Assault, and the ability resolve.
func mustActivateAssault(t *testing.T, g *engine.Game) {
	t.Helper()

	var assault model.ObjectID
	for _, id := range g.Permanents(0) {
		switch mustObject(t, g, id).Name {
		case "Mountain":
			if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
			}
		case "Aggravated Assault":
			assault = id
		}
	}
	if err := g.ActivateAbility(0, assault, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Aggravated Assault) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// mustAttack has player 0 attack player 1 with the creature.
func mustAttack(t *testing.T, g *engine.Game, creature model.ObjectID) {
	t.Helper()

	mustDeclareAttackers(t, g, model.Attack{Attacker: creature, Defender: 1})
}
