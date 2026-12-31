package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKangAndItsTargetAreGoadedWhileYouControlKang checks "When Kang enters, choose target creature an opponent controls. Kang and that creature are goaded for as long
// as you control Kang." and "Whenever one or more goaded creatures attack, put a +1/+1 counter on target creature you control.": the goading lasts past the next turn
// of Kang's controller and ends with their control of Kang (611.2b, 701.15a).
func TestKangAndItsTargetAreGoadedWhileYouControlKang(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island"}
	s := searchStart("Kang, Suspicious Captain")
	s.Players[0].Hand = append(s.Players[0].Hand, "Beast Within")
	s.Players[0].Library, s.Players[1].Library = engine.NewLibrary(library...), engine.NewLibrary(library...)
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary(library...)})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Darksteel Myr"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	bears, myr := g.Permanents(1)[0], mustPermanentNamed(t, g, 0, "Darksteel Myr")

	mustCastAndResolve(t, g, "Kang, Suspicious Captain")
	kang := mustPermanentNamed(t, g, 0, "Kang, Suspicious Captain")
	if !g.IsGoaded(kang.ID) || !g.IsGoaded(bears) || g.IsGoaded(myr.ID) {
		t.Errorf("IsGoaded(Kang), IsGoaded(Grizzly Bears), IsGoaded(Darksteel Myr) = %t, %t, %t, want true, true, false", g.IsGoaded(kang.ID), g.IsGoaded(bears), g.IsGoaded(myr.ID))
	}

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	attack := []model.Attack{{Attacker: bears, Defender: 2}}
	if got := g.AttackOptions(1); !slices.Equal(got, attack) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", got, attack)
	}
	if err := g.DeclareAttackers(1, attack); err != nil {
		t.Fatalf("DeclareAttackers(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if got := countersOfPlayerZero(g); got != 1 {
		t.Errorf("player 0's permanents have %d +1/+1 counters, want 1", got)
	}

	mustPassTo(t, g, 6, model.StepPrecombatMain)
	if !g.IsGoaded(bears) {
		t.Error("IsGoaded(Grizzly Bears) = false, want true: its controller's next turn is no end to it")
	}
	mustCast(t, g, "Beast Within", model.TargetObject(kang.ID))
	mustResolveStack(t, g)
	if g.IsGoaded(bears) {
		t.Error("IsGoaded(Grizzly Bears) = true, want false: Kang left")
	}
}

// TestKangPutsOneCounterForAllTheGoadedCreaturesThatAttack checks "Whenever one or more goaded creatures attack": two goaded creatures declared at once trigger it once (603.2c),
// and its target is a creature its controller controls.
func TestKangPutsOneCounterForAllTheGoadedCreaturesThatAttack(t *testing.T) {
	t.Parallel()

	s := searchStart("Beast Within")
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island")})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Koloth, Tribble Hunter"}, engine.Permanent{Card: "Kang, Suspicious Captain"})
	var offered []string
	g := mustGameChoosingAt(t, seeingTargets{&offered}, s)

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	tribbles := g.Permanents(1)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: tribbles[0], Defender: 2}, {Attacker: tribbles[1], Defender: 2}}); err != nil {
		t.Fatalf("DeclareAttackers(1, both Tribbles) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countersOfPlayerZero(g); got != 1 {
		t.Errorf("player 0's permanents have %d +1/+1 counters, want 1", got)
	}
	slices.Sort(offered)
	if want := []string{"Kang, Suspicious Captain", "Koloth, Tribble Hunter", "Tribble Token", "Tribble Token"}; !slices.Equal(offered, want) {
		t.Errorf("targets = %q, want %q: the creatures player 0 controls", offered, want)
	}
}

// TestKangPutsNoCounterForCreaturesThatAreNotGoaded checks "one or more goaded creatures": an attack of a creature nothing goaded triggers nothing.
func TestKangPutsNoCounterForCreaturesThatAreNotGoaded(t *testing.T) {
	t.Parallel()

	s := searchStart("Beast Within")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Kang, Suspicious Captain"}, engine.Permanent{Card: "Grizzly Bears"})
	g := mustGameAt(t, s)

	mustAttackPlayerOne(t, g, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)

	if got := countersOfPlayerZero(g); got != 0 {
		t.Errorf("player 0's permanents have %d +1/+1 counters, want 0", got)
	}
}

// countersOfPlayerZero is how many +1/+1 counters the permanents player 0 controls have.
func countersOfPlayerZero(g *engine.Game) int {
	n := 0
	for _, id := range g.Permanents(0) {
		o, _ := g.Object(id)
		n += o.Counters.Of(model.CounterKindPlusOnePlusOne)
	}
	return n
}
