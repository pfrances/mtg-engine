package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMarchesasDecreeCostsTheAttackersControllerALife checks both its abilities: entering crowns you, and a creature that attacks you costs its controller 1 life.
// The creature that then deals combat damage to you takes the crown (726.2).
func TestMarchesasDecreeCostsTheAttackersControllerALife(t *testing.T) {
	t.Parallel()

	start := monarchStart([]string{"Marchesa's Decree"}, append(permanentsNamed("Swamp", "Swamp", "Swamp", "Swamp"), theirs("Grizzly Bears")...)...)
	g := mustGameAt(t, start)
	mustCastAndResolve(t, g, "Marchesa's Decree")
	wantMonarch(t, g, 0)

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []engine.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if got := mustPlayer(t, g, 1).Life; got != 19 {
		t.Errorf("Player(1).Life = %d, want 19", got)
	}

	mustPassTo(t, g, 4, model.StepPostcombatMain)
	wantMonarch(t, g, 1)
}

// TestMarchesasDecreeCostsALifeForAnAttackOnYourPlaneswalker checks "or a planeswalker you control".
func TestMarchesasDecreeCostsALifeForAnAttackOnYourPlaneswalker(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
	s := monarchStart(nil, append(theirs("Grizzly Bears"), append(permanentsNamed("Marchesa's Decree"), liliana)...)...)
	g := mustGameAt(t, s)

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []engine.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0, Planeswalker: mustPermanentNamed(t, g, 0, "Liliana, the Last Hope").ID}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 19 {
		t.Errorf("Player(1).Life = %d, want 19", got)
	}
}

// TestMarchesasDecreeCostsNothingForAnAttackOnAnotherPlayer checks "attacks you or a planeswalker you control".
func TestMarchesasDecreeCostsNothingForAnAttackOnAnotherPlayer(t *testing.T) {
	t.Parallel()

	s := monarchStart(nil, permanentsNamed("Marchesa's Decree", "Grizzly Bears")...)
	g := mustGameAt(t, s)

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1})

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want nothing to have triggered", names(g, got))
	}
}
