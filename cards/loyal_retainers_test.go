package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// retainersStart is a start of player 0's turn at the step, in which they control Loyal Retainers and have a legendary creature card in their graveyard.
func retainersStart(step model.Step) engine.Start {
	return engine.Start{
		Turn: 3, Step: step,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest"), Graveyard: []string{"Tobias Andrion"}},
			{Life: 20, Library: engine.NewLibrary("Forest")},
		},
		Battlefield: []engine.Permanent{{Card: "Loyal Retainers"}},
	}
}

// activateRetainers has player 0 activate Loyal Retainers, targeting the card of their graveyard.
func activateRetainers(g *engine.Game) error {
	targets := [][]model.Target{{model.TargetObject(g.Graveyard(0)[0])}}
	return g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{Targets: targets})
}

func TestLoyalRetainersReturnsALegendaryCreatureBeforeAttackersAreDeclared(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, retainersStart(model.StepPrecombatMain))
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)

	if err := activateRetainers(g); err != nil {
		t.Fatalf("ActivateAbility() in the beginning of combat step returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Tobias Andrion")
}

func TestLoyalRetainersCantBeActivatedOnceAttackersAreDeclared(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, retainersStart(model.StepPrecombatMain))
	for _, step := range []model.Step{model.StepDeclareAttackers, model.StepPostcombatMain} {
		mustPassTo(t, g, 3, step)
		if q, _ := g.Question(); q.Kind == engine.QuestionKindAttackers {
			mustDeclareAttackers(t, g)
			if q.Player != 0 {
				t.Fatalf("Question().Player = %d, want 0", q.Player)
			}
		}
		if err := activateRetainers(g); !errors.Is(err, engine.ErrCantActivateNow) {
			t.Errorf("ActivateAbility() in step %v = %v, want %v", step, err, engine.ErrCantActivateNow)
		}
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	mustPass(t, g, 1)
	if err := activateRetainers(g); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() on the opponent's turn = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	if err := activateRetainers(g); err != nil {
		t.Errorf("ActivateAbility() on your next turn returned unexpected error: %v", err)
	}
}

func TestLoyalRetainersCantBeActivatedInAGameStartedAfterAttackersAreDeclared(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, retainersStart(model.StepPostcombatMain))

	if err := activateRetainers(g); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() in a start at the postcombat main phase = %v, want %v", err, engine.ErrCantActivateNow)
	}
}
