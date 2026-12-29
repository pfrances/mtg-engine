package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestQueenMotherRamondaKeepsSmallCreaturesFromAttackingYouWhileYoureTheMonarch checks both its abilities, and that a planeswalker of yours isn't "you".
func TestQueenMotherRamondaKeepsSmallCreaturesFromAttackingYouWhileYoureTheMonarch(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
	battlefield := append(theirs("Grizzly Bears", "Hill Giant"), append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains"), liliana)...)
	g := mustGameAt(t, monarchStart([]string{"Queen Mother Ramonda"}, battlefield...))
	mustCastAndResolve(t, g, "Queen Mother Ramonda")
	wantMonarch(t, g, 0)
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	bears, giant := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, mustPermanentNamed(t, g, 1, "Hill Giant").ID
	planeswalker := mustPermanentNamed(t, g, 0, "Liliana, the Last Hope").ID
	if err := g.DeclareAttackers(1, []engine.Attack{{Attacker: bears, Defender: 0}}); !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers(Grizzly Bears at you) error = %v, want %v", err, engine.ErrCantAttack)
	}
	if err := g.DeclareAttackers(1, []engine.Attack{{Attacker: bears, Defender: 0, Planeswalker: planeswalker}, {Attacker: giant, Defender: 0}}); err != nil {
		t.Errorf("DeclareAttackers(Grizzly Bears at your planeswalker, Hill Giant at you) returned unexpected error: %v", err)
	}
}

// TestQueenMotherRamondaKeepsNobodyFromAttackingWhileYoureNotTheMonarch checks "as long as you're the monarch".
func TestQueenMotherRamondaKeepsNobodyFromAttackingWhileYoureNotTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, append(permanentsNamed("Queen Mother Ramonda"), theirs("Grizzly Bears")...)...))
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(1, []engine.Attack{{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0}}); err != nil {
		t.Errorf("DeclareAttackers(Grizzly Bears at you) returned unexpected error: %v", err)
	}
}
