package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMisleadingSignpostReselectsWhomAnAttackingCreatureAttacks checks "When this artifact enters during the declare attackers step, you may reselect which player or
// permanent target attacking creature is attacking." (508.7): entering in a later step, it reselects nothing.
func TestMisleadingSignpostReselectsWhomAnAttackingCreatureAttacks(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		step model.Step
		want []int
	}{{model.StepDeclareAttackers, []int{20, 20, 18}}, {model.StepDeclareBlockers, []int{18, 20, 20}}} {
		g := mustGameChoosingAt(t, attacks(2), engine.Start{
			Turn: 4, Active: 1, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Misleading Signpost"}}, {Life: 20}, {Life: 20}},
			Battlefield: append(lands("Island", 3), theirs("Grizzly Bears")...),
		})
		mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
		mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: g.Permanents(1)[0], Defender: 0})
		mustPassTo(t, g, g.Turn(), test.step)
		mustPass(t, g, 1) // player 1
		mustPass(t, g, 2) // player 2

		mustCastFromHandAndResolve(t, g)
		mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)

		if got := lifeOfEach(g); !slices.Equal(got, test.want) {
			t.Errorf("entering in step %v: life totals = %v, want %v", test.step, got, test.want)
		}
	}
}

// TestMisleadingSignpostAddsBlue checks "{T}: Add {U}.".
func TestMisleadingSignpostAddsBlue(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Opt"}, permanentsNamed("Misleading Signpost")...))

	if got := mustCastAndCount(t, g); got != 1 {
		t.Errorf("hand after Opt = %d cards, want the one drawn", got)
	}
}
