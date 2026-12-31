package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const sue = "Invisible Woman"

// TestInvisibleWomanMakesAWallAtCombatAfterANoncreatureSpell checks "At the beginning of combat on your turn, if you've cast a noncreature spell this turn, create
// a 0/3 colorless Wall creature token with defender and reach.".
func TestInvisibleWomanMakesAWallAtCombatAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		opt  bool
		want int
	}{{true, 1}, {false, 0}} {
		g := mustPassToCombatAfterOpt(t, nil, c.opt, permanentsNamed(sue)...)

		if got := countNamed(g, 0, "Wall Token"); got != c.want {
			t.Errorf("Walls with Opt cast %t = %d, want %d", c.opt, got, c.want)
		}
	}
}

// TestInvisibleWomanPaidForHidesAndStrengthensACreature checks "Whenever you attack, you may pay {R}{G}{W}{U}. When you do, target creature gets +1/+0 until end of
// turn for each creature you control and can't be blocked this turn.".
func TestInvisibleWomanPaidForHidesAndStrengthensACreature(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Hill Giant"}, mainPhase(nil,
		with(theirs("Serra Angel"), "Hill Giant", sue, "Grizzly Bears", "Mountain", "Forest", "Plains", "Island")...))

	mustPassToBlocks(t, g, "Hill Giant")

	if got, want := powerToughness(t, g, "Hill Giant"), [2]int{6, 3}; got != want {
		t.Errorf("Hill Giant is %v, want %v", got, want)
	}
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Serra Angel").ID, Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID}}); err == nil {
		t.Error("Hill Giant was blocked, want it refused")
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got, want := powerToughness(t, g, "Hill Giant"), [2]int{3, 3}; got != want {
		t.Errorf("Hill Giant on the next turn is %v, want %v", got, want)
	}
}

// TestInvisibleWomanUnpaidHidesNothing checks "you may pay ... When you do": without the mana, no creature is strengthened.
func TestInvisibleWomanUnpaidHidesNothing(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Hill Giant"}, mainPhase(nil, permanentsNamed("Hill Giant", sue)...))

	mustPassToBlocks(t, g, "Hill Giant")

	if got, want := powerToughness(t, g, "Hill Giant"), [2]int{3, 3}; got != want {
		t.Errorf("Hill Giant is %v, want %v", got, want)
	}
}

// TestInvisibleWomanIgnoresAnOpponentsAttack checks "Whenever you attack": nothing is paid for theirs.
func TestInvisibleWomanIgnoresAnOpponentsAttack(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Grizzly Bears"), sue, "Mountain", "Forest", "Plains", "Island")...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: g.Permanents(1)[0], Defender: 0})
	mustResolveStack(t, g)

	if got := tappedPermanents(g); got != 0 {
		t.Errorf("tapped permanents of yours = %d, want 0", got)
	}
}
