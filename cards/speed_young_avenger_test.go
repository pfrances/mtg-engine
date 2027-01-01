package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const speed = "Speed, Young Avenger"

// TestSpeedMakesAHastyCreatureOutrunSlowOnes checks "Haste" and "Whenever you cast a noncreature spell, you may pay {1}. When you do, target creature with haste
// can't be blocked this turn except by creatures with haste.".
func TestSpeedMakesAHastyCreatureOutrunSlowOnes(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		blocker string
		blocks  bool
	}{{"Grizzly Bears", false}, {"Bloodbraid Elf", true}} {
		var offered []string
		g := mustGameChoosingAt(t, offeredTargets{names: &offered}, mainPhase([]string{"Opt"}, with(theirs(c.blocker), speed, "Hill Giant", "Island", "Island")...))
		mustCastFromHandAndResolve(t, g)

		for _, name := range offered {
			if name == "Hill Giant" {
				t.Error("Hill Giant, which has no haste, was offered as a target")
			}
		}
		mustPassToBlocks(t, g, speed)
		block := []model.Block{{Blocker: mustPermanentNamed(t, g, 1, c.blocker).ID, Attacker: mustPermanentNamed(t, g, 0, speed).ID}}
		if err := g.DeclareBlockers(1, block); (err == nil) != c.blocks {
			t.Errorf("%s blocking Speed returned %v", c.blocker, err)
		}
	}
}

// TestSpeedSeesNoCreatureSpell checks "noncreature spell".
func TestSpeedSeesNoCreatureSpell(t *testing.T) {
	t.Parallel()

	var offered []string
	g := mustGameChoosingAt(t, offeredTargets{names: &offered}, mainPhase([]string{"Grizzly Bears"}, permanentsNamed(speed, "Forest", "Forest", "Island")...))

	mustCastFromHandAndResolve(t, g)

	if len(offered) != 0 {
		t.Errorf("targets offered = %v, want none", offered)
	}
}

// TestSpeedOutrunsSlowCreaturesOnlyThisTurnAndOnlyPaidFor checks "you may pay {1}. When you do" and "this turn": a Bear blocks Speed with no mana to pay, or
// on a later turn.
func TestSpeedOutrunsSlowCreaturesOnlyThisTurnAndOnlyPaidFor(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		islands []string
		turn    int
	}{{[]string{"Island"}, 3}, {[]string{"Island", "Island"}, 5}} {
		g := mustGameAt(t, mainPhase([]string{"Opt"}, with(theirs("Grizzly Bears"), append([]string{speed}, c.islands...)...)...))
		mustCastFromHandAndResolve(t, g)
		mustPassTo(t, g, c.turn, model.StepPrecombatMain)

		mustPassToBlocks(t, g, speed)

		block := model.Block{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: mustPermanentNamed(t, g, 0, speed).ID}
		if err := g.DeclareBlockers(1, []model.Block{block}); err != nil {
			t.Errorf("turn %d with %d Islands: blocking Speed returned %v", c.turn, len(c.islands), err)
		}
	}
}

// TestSpeedSeesNoOpponentsSpell checks "Whenever you cast": nothing is paid for theirs.
func TestSpeedSeesNoOpponentsSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, speed, "Island"))

	mustOpponentCastAndResolve(t, g)

	if got := tappedPermanents(g); got != 0 {
		t.Errorf("tapped permanents of yours = %d, want 0", got)
	}
}
