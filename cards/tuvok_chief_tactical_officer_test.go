package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const tuvok = "Tuvok, Chief Tactical Officer"

// TestTuvokReselectsWhomAnAttackingCreatureAttacks checks "When Tuvok enters during the declare attackers step, choose up to two target attacking creatures.
// For each of them, you may reselect which player or permanent that creature is attacking. (A creature can't attack its controller.)" (508.7, 508.7a, 508.7c).
func TestTuvokReselectsWhomAnAttackingCreatureAttacks(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		chooser engine.Chooser
		step    model.Step
		want    []int
	}{
		"another_opponent_of_its_controller":                 {chooser: attacks(2), step: model.StepDeclareAttackers, want: []int{20, 20, 18}},
		"left_as_it_was":                                     {chooser: reselectingNothing{}, step: model.StepDeclareAttackers, want: []int{18, 20, 20}},
		"no_trigger_once_the_declare_attackers_step_is_over": {chooser: attacks(2), step: model.StepDeclareBlockers, want: []int{18, 20, 20}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustFlashInTuvok(t, tc.chooser, tc.step)

			if got := []int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life, mustPlayer(t, g, 2).Life}; !slices.Equal(got, tc.want) {
				t.Errorf("life totals = %v, want %v", got, tc.want)
			}
		})
	}
}

// reselectingNothing is a Chooser that takes every target and reselects what none of them attacks.
type reselectingNothing struct{}

func (reselectingNothing) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionChooseAttacked {
		return nil, true
	}
	return allTargets{}.Choose(v, c)
}

// mustFlashInTuvok has player 1 reach the step with their Grizzly Bears, attacking player 0 if it is the declare attackers step or a later one, and player 0
// cast Tuvok there and resolve what that does, choosing with the chooser.
func mustFlashInTuvok(t *testing.T, chooser engine.Chooser, step model.Step) *engine.Game {
	t.Helper()

	g := mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tuvok}}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	})
	if step != model.StepPrecombatMain {
		mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
		if err := g.DeclareAttackers(1, []model.Attack{{Attacker: g.Permanents(1)[0], Defender: 0}}); err != nil {
			t.Fatalf("DeclareAttackers returned unexpected error: %v", err)
		}
		mustPassTo(t, g, g.Turn(), step)
	}
	mustPass(t, g, 1) // player 1
	mustPass(t, g, 2) // player 2
	mustCastFromHandAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	return g
}
