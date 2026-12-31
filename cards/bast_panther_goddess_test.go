package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestBastCantAttackUnlessYouControlThreeCreatures checks "Bast can't attack or block unless you control three or more creatures.", on the attack.
func TestBastCantAttackUnlessYouControlThreeCreatures(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		others  []string
		attacks bool
	}{
		{others: []string{"Grizzly Bears"}},
		{others: []string{"Grizzly Bears", "Hill Giant"}, attacks: true},
	} {
		g := mustGameAt(t, mainPhase(nil, with(theirs("Hill Giant"), append([]string{"Bast, Panther Goddess"}, tc.others...)...)...))
		mustPassTo(t, g, 3, model.StepDeclareAttackers)

		err := g.DeclareAttackers(0, []model.Attack{{Attacker: mustPermanentNamed(t, g, 0, "Bast, Panther Goddess").ID, Defender: 1}})

		if (err == nil) != tc.attacks {
			t.Errorf("with %q: DeclareAttackers returned error %v, want it attack = %t", tc.others, err, tc.attacks)
		}
	}
}

// TestBastCantBlockUnlessYouControlThreeCreatures checks the same, on the block.
func TestBastCantBlockUnlessYouControlThreeCreatures(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		others []string
		blocks bool
	}{
		{others: []string{"Grizzly Bears"}},
		{others: []string{"Grizzly Bears", "Hill Giant"}, blocks: true},
	} {
		s := mainPhase(nil, append(theirs("Hill Giant"), permanentsNamed(append([]string{"Bast, Panther Goddess"}, tc.others...)...)...)...)
		s.Active = 1
		g := mustGameAt(t, s)
		giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
		mustPassTo(t, g, 3, model.StepDeclareAttackers)
		mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: giant, Defender: 0})
		mustPassTo(t, g, 3, model.StepDeclareBlockers)

		err := g.DeclareBlockers(0, []model.Block{{Blocker: mustPermanentNamed(t, g, 0, "Bast, Panther Goddess").ID, Attacker: giant}})

		if (err == nil) != tc.blocks {
			t.Errorf("with %q: DeclareBlockers returned error %v, want it block = %t", tc.others, err, tc.blocks)
		}
	}
}

// TestBastRaisesAnAttackingCreatureByYourNumberOfCreatures checks "Whenever you attack, target attacking creature gets +X/+X until end of turn, where X
// is the number of creatures you control.": Bast needn't attack, and a creature that
// stays back is no target.
func TestBastRaisesAnAttackingCreatureByYourNumberOfCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Hill Giant", "Grizzly Bears"}, mainPhase(nil, with(theirs("Hill Giant"), "Bast, Panther Goddess", "Grizzly Bears", "Hill Giant")...))

	mustAttackWith(t, g, []string{"Grizzly Bears"}, []model.PlayerID{1})
	mustResolveStack(t, g)

	wantStats(t, g, model.KeywordReach, stats{0, "Grizzly Bears", 5, 5, false}, stats{0, "Hill Giant", 3, 3, false})
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	wantStats(t, g, model.KeywordReach, stats{0, "Grizzly Bears", 2, 2, false})
}

// TestBastSeesNoAttackOfAnOpponents checks "Whenever you attack".
func TestBastSeesNoAttackOfAnOpponents(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Hill Giant"), "Bast, Panther Goddess")...)
	s.Active = 1
	g := mustGameAt(t, s)
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: giant, Defender: 0})

	if got := len(g.Stack()); got != 0 {
		t.Errorf("%d abilities are on the stack, want none", got)
	}
}
