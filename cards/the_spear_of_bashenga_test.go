package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheSpearOfBashengaDestroysATappedPermanentOfTheMonarchItsCreatureAttacks checks its bonus and its attack trigger.
func TestTheSpearOfBashengaDestroysATappedPermanentOfTheMonarchItsCreatureAttacks(t *testing.T) {
	t.Parallel()

	spear := engine.Permanent{Card: "The Spear of Bashenga", AttachedTo: 1}
	other := theirs("Hill Giant", "Forest", "Throne of the High City", "Forest", "Forest", "Forest", "Forest")
	other[0].Tapped, other[1].Tapped = true, true
	g := mustGameAt(t, monarchStart(nil, append([]engine.Permanent{{Card: "Grizzly Bears"}, spear}, other...)...))
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, mustPermanentNamed(t, g, 1, "Throne of the High City").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustAttackWithFirstAndResolve(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if mustObject(t, g, bears.ID).Power != 4 || !bears.Keywords.Has(model.KeywordVigilance) {
		t.Errorf("Grizzly Bears = power %d with vigilance %t, want 4 with vigilance", mustObject(t, g, bears.ID).Power, bears.Keywords.Has(model.KeywordVigilance))
	}
	if n := permanentsCount(g, "Hill Giant"); n != 0 {
		t.Errorf("there are %d Hill Giants, want the tapped one destroyed", n)
	}
}

// TestTheSpearOfBashengaCrownsYouAsItEntersWhileThereIsNoMonarch checks its entering.
func TestTheSpearOfBashengaCrownsYouAsItEntersWhileThereIsNoMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"The Spear of Bashenga"}, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "The Spear of Bashenga")

	wantMonarch(t, g, 0)
}

// TestTheSpearOfBashengaLeavesTheMonarchThereIs checks "if there is no monarch".
func TestTheSpearOfBashengaLeavesTheMonarchThereIs(t *testing.T) {
	t.Parallel()

	battlefield := append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains"), theirs("Throne of the High City", "Forest", "Forest", "Forest", "Forest")...)
	g := mustGameAt(t, monarchStart([]string{"The Spear of Bashenga"}, battlefield...))
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, mustPermanentNamed(t, g, 1, "Throne of the High City").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustCastAndResolve(t, g, "The Spear of Bashenga")

	wantMonarch(t, g, 1)
}

// TestTheSpearOfBashengaDoesntTriggerWhileThereIsNoMonarch: the creature it equips attacks a player while nobody is the monarch (726.5).
func TestTheSpearOfBashengaDoesntTriggerWhileThereIsNoMonarch(t *testing.T) {
	t.Parallel()

	equipped := theirs("Grizzly Bears", "The Spear of Bashenga")
	equipped[1].AttachedTo = 1
	mine := permanentsNamed("Hill Giant")
	mine[0].Tapped = true
	g := mustGameAt(t, monarchStart(nil, append(equipped, mine...)...))
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Hill Giant")
}
