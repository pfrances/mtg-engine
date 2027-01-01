package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTauntFromTheRampartGoadsTheirCreaturesWhichCantBlock checks "Goad all creatures your opponents control. Until your next turn, those creatures can't block.".
func TestTauntFromTheRampartGoadsTheirCreaturesWhichCantBlock(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Taunt from the Rampart"},
		with(theirs("Serra Angel"), "Plains", "Mountain", "Plains", "Mountain", "Plains", "Hill Giant")...))
	mustCastFromHandAndResolve(t, g)

	angel := mustPermanentNamed(t, g, 1, "Serra Angel").ID
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: angel, Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID}}); err == nil { // with none that can block, they aren't asked for blockers at all
		t.Error("their creature blocked, want it refused")
	}

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, nil); err == nil {
		t.Error("their goaded creature stayed home, want it forced to attack")
	}
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: angel, Defender: 0})

	mustPassTo(t, g, 5, model.StepDeclareAttackers) // your next turn has come: they block again
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: 1})
	mustPassTo(t, g, 5, model.StepDeclareBlockers)
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: angel, Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID}}); err != nil {
		t.Errorf("DeclareBlockers on your next turn returned unexpected error: %v", err)
	}
}

// TestTauntFromTheRampartLeavesYourCreatures checks "creatures your opponents control": yours attack or not as you like, and can block.
func TestTauntFromTheRampartLeavesYourCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Taunt from the Rampart"},
		with(nil, "Plains", "Mountain", "Plains", "Mountain", "Plains", "Hill Giant")...))
	mustCastFromHandAndResolve(t, g)

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g)
}

// TestTauntFromTheRampartLastsUntilYourNextTurn checks "Until your next turn": in the second opponent's turn, their creatures still can't block.
func TestTauntFromTheRampartLastsUntilYourNextTurn(t *testing.T) {
	t.Parallel()

	s := threePlayers(with([]engine.Permanent{{Card: "Serra Angel", Owner: 1, EnteredUnder: 1}, {Card: "Serra Angel", Owner: 2, EnteredUnder: 2}},
		"Plains", "Mountain", "Plains", "Mountain", "Plains")...)
	s.Players[0].Hand = []string{"Taunt from the Rampart"}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	angel := g.Permanents(1)[0]
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: angel, Defender: 2})
	mustPassTo(t, g, 4, model.StepDeclareBlockers)

	if err := g.DeclareBlockers(2, []model.Block{{Blocker: g.Permanents(2)[0], Attacker: angel}}); err == nil {
		t.Error("their creature blocked before your next turn, want it refused")
	}
}
