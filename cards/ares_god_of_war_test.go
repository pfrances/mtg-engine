package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustFightTheAngel has player 0's creatures attack into player 1's Serra Angel, which blocks the first of them, up to the end of what its combat damage triggers.
func mustFightTheAngel(t *testing.T, attackers ...string) *engine.Game {
	t.Helper()

	g, attacking, defending := mustAttackedGame(t, attackers, []string{"Serra Angel"})
	mustDeclareBlockers(t, g, model.Block{Blocker: defending[0], Attacker: attacking[0]})
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)
	return g
}

// TestAresReturnsAnAttackingCreatureOfYoursThatDies checks "Whenever an attacking creature you control dies, return that card to its owner's hand.":
// the creature is seen as it last was, attacking (603.10a).
func TestAresReturnsAnAttackingCreatureOfYoursThatDies(t *testing.T) {
	t.Parallel()

	g := mustFightTheAngel(t, "Typhoid Rats", "Ares, God of War")

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Typhoid Rats"}) {
		t.Errorf("hand = %v, want Typhoid Rats", got)
	}
}

// TestAresReturnsItselfAsItDiesAttacking checks "an attacking creature you control", which Ares is as it dies.
func TestAresReturnsItselfAsItDiesAttacking(t *testing.T) {
	t.Parallel()

	g := mustFightTheAngel(t, "Ares, God of War")

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Ares, God of War"}) {
		t.Errorf("hand = %v, want Ares, God of War", got)
	}
}

// TestAresLeavesWhatDiesWithoutAttacking checks "attacking": a creature of yours that stayed home as Ares attacked, then dies, stays in the graveyard.
func TestAresLeavesWhatDiesWithoutAttacking(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, permanentsNamed("Ares, God of War", "Grizzly Bears", "Mountain")...))
	ares, bears := g.Permanents(0)[0], g.Permanents(0)[1]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: ares, Defender: 1})
	mustCastAt(t, g, bears)

	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("hand = %v, want none: the Grizzly Bears wasn't attacking", names(g, got))
	}
}

// TestAresLeavesAnOpponentsAttackingCreature checks "you control": an opponent's creature that dies attacking stays in the graveyard.
func TestAresLeavesAnOpponentsAttackingCreature(t *testing.T) {
	t.Parallel()

	g, _, defending := mustAttackedGame(t, []string{"Typhoid Rats"}, []string{"Ares, God of War"})
	mustDeclareBlockers(t, g, model.Block{Blocker: defending[0], Attacker: g.Permanents(0)[0]})
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)

	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("hand = %v, want none: Ares is player 1's", names(g, got))
	}
}

// TestAresAttacksEachCombatIfAble checks "Ares attacks each combat if able.": declaring no attackers is refused.
func TestAresAttacksEachCombatIfAble(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Ares, God of War")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(0, nil); !errors.Is(err, engine.ErrUnobeyedRequirement) {
		t.Errorf("DeclareAttackers(0, nil) error = %v, want %v", err, engine.ErrUnobeyedRequirement)
	}
}
