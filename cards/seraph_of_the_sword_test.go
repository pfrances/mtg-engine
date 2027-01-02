package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSeraphOfTheSwordIsDealtNoCombatDamage checks "Prevent all combat damage that would be dealt to this creature.": it still deals its own.
func TestSeraphOfTheSwordIsDealtNoCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Serra Angel"), "Seraph of the Sword")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker, blocker := g.Permanents(0)[0], g.Permanents(1)[0]
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passRound(t, g)
	mustDeclareBlockers(t, g, model.Block{Blocker: blocker, Attacker: attacker})
	mustPassTo(t, g, 3, model.StepEndOfCombat)

	if got := mustPermanent(t, g, attacker).Damage; got != 0 {
		t.Errorf("Seraph of the Sword has %d damage, want none", got)
	}
	if got := mustPermanent(t, g, blocker).Damage; got != 3 {
		t.Errorf("Serra Angel has %d damage, want 3", got)
	}
}

// TestSeraphOfTheSwordIsDealtOtherDamage checks "combat damage": a spell's still is, as is a blocker's to another creature.
func TestSeraphOfTheSwordIsDealtOtherDamage(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Abrade"}, permanentsNamed("Seraph of the Sword", "Mountain", "Mountain")...))
	target := mustPermanentNamed(t, g, 0, "Seraph of the Sword").ID

	choices := engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(target)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(Abrade) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Seraph of the Sword"); got != 0 {
		t.Errorf("Seraph of the Sword survived Abrade's 3 damage")
	}
}

// TestSeraphOfTheSwordPreventsNothingDealtToAnother checks "to this creature".
func TestSeraphOfTheSwordPreventsNothingDealtToAnother(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Serra Angel"), "Seraph of the Sword", "Grizzly Bears")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker, blocker := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, g.Permanents(1)[0]
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passRound(t, g)
	mustDeclareBlockers(t, g, model.Block{Blocker: blocker, Attacker: attacker})
	mustPassTo(t, g, 3, model.StepEndOfCombat)

	if got := countNamed(g, 0, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears survived Serra Angel's 4 damage")
	}
}
