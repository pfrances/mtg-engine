package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestPugnaciousHammerskullGetsAStunCounterWhenItAttacksWithoutAnotherDinosaurOfYours checks "Whenever this creature attacks while you don't control another Dinosaur,
// put a stun counter on it.", an opponent's Dinosaur left out. The counter is removed instead of Hammerskull untapping in its controller's untap step.
func TestPugnaciousHammerskullGetsAStunCounterWhenItAttacksWithoutAnotherDinosaurOfYours(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, append(permanentsNamed("Pugnacious Hammerskull"), theirs("Gigantosaurus")...)...))
	mustReachDeclareAttackersOfTurn(t, g, 3)
	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})
	mustResolveStack(t, g)
	wantStunCounters(t, g, 1, 1)

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	wantStunCounters(t, g, 1, 0)
	if o, _ := g.Object(1); !o.Tapped {
		t.Error("Pugnacious Hammerskull is untapped, want tapped: its stun counter was removed instead")
	}
}

// TestPugnaciousHammerskullGetsNoStunCounterBesideAnotherDinosaurOfYours checks "while you don't control another Dinosaur".
func TestPugnaciousHammerskullGetsNoStunCounterBesideAnotherDinosaurOfYours(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("Pugnacious Hammerskull", "Gigantosaurus")...))
	mustReachDeclareAttackersOfTurn(t, g, 3)
	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})

	if stack := g.Stack(); len(stack) != 0 {
		t.Errorf("Stack() = %v, want no ability", names(g, stack))
	}
}
