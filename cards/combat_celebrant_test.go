package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Exerting Combat Celebrant as it attacks untaps the other creatures its controller controls, not it, and adds a combat phase in which they attack again (701.43a, 607.2h, 500.8).
func TestCombatCelebrantExertedUntapsTheOtherCreaturesAndAddsACombatPhase(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, celebrantStart("Combat Celebrant", "Grizzly Bears"))
	celebrant, bears := g.Permanents(0)[0], g.Permanents(0)[1]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: celebrant, Defender: 1, Exert: true}, model.Attack{Attacker: bears, Defender: 1})
	mustResolveStack(t, g)

	if mustPermanent(t, g, bears).Tapped {
		t.Error("Object(Grizzly Bears).Tapped = true, want the exert to have untapped it")
	}
	if !mustPermanent(t, g, celebrant).Tapped {
		t.Error("Object(Combat Celebrant).Tapped = false, want it to stay tapped, as only the others untap")
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustPass(t, g, 0)
	mustPass(t, g, 1)
	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Fatalf("Step() after the combat = %v, want the beginning of the added combat", got)
	}
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if got, want := mustPlayer(t, g, 1).Life, 12; got != want { // 4 + 2 in the first combat, 2 in the second
		t.Errorf("Player(1).Life after both combats = %d, want %d", got, want)
	}
}

// An exerted creature doesn't untap during its controller's next untap step, and does in the one after it (701.43a).
func TestCombatCelebrantExertedStaysTappedThroughOneUntapStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, celebrantStart("Combat Celebrant"))
	celebrant := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: celebrant, Defender: 1, Exert: true})

	mustPassTo(t, g, 5, model.StepUpkeep)
	if !mustPermanent(t, g, celebrant).Tapped {
		t.Error("Object(Combat Celebrant).Tapped = false after its controller's next untap step, want true")
	}
	mustPassTo(t, g, 7, model.StepUpkeep)
	if mustPermanent(t, g, celebrant).Tapped {
		t.Error("Object(Combat Celebrant).Tapped = true after the untap step after that one, want false")
	}
	mustPassTo(t, g, 7, model.StepDeclareAttackers)
	if !g.CanExert(celebrant) {
		t.Error("CanExert(Combat Celebrant) = false in a later turn than it was exerted in, want true")
	}
}

// A creature that hasn't been exerted this turn may be, so the Celebrant another one's exert untaps may attack again but not be exerted (701.43d).
func TestCombatCelebrantIsExertedOnceEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, celebrantStart("Combat Celebrant", "Combat Celebrant"))
	first, second := g.Permanents(0)[0], g.Permanents(0)[1]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: first, Defender: 1, Exert: true}, model.Attack{Attacker: second, Defender: 1})
	if got := g.Stack(); len(got) != 1 {
		t.Fatalf("Stack() after exerting one of the two = %v, want its ability alone", names(g, got))
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: second, Defender: 1, Exert: true})
	mustResolveStack(t, g)

	if mustPermanent(t, g, first).Tapped {
		t.Fatal("Object(the first Combat Celebrant).Tapped = true, want the second one's exert to have untapped it")
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if g.CanExert(first) {
		t.Error("CanExert(the Celebrant exerted this turn) = true, want false")
	}
	err := g.DeclareAttackers(0, []model.Attack{{Attacker: first, Defender: 1, Exert: true}})
	if err == nil {
		t.Fatal("DeclareAttackers exerting it again succeeded, want an error")
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: first, Defender: 1})
}

// Attacking without exerting does nothing more: no ability triggers, and the creature untaps as usual.
func TestCombatCelebrantNotExerted(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, celebrantStart("Combat Celebrant"))
	celebrant := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if !g.CanExert(celebrant) {
		t.Fatal("CanExert(Combat Celebrant) = false, want true")
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: celebrant, Defender: 1})

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want nothing", names(g, got))
	}
	mustPassTo(t, g, 5, model.StepUpkeep)
	if mustPermanent(t, g, celebrant).Tapped {
		t.Error("Object(Combat Celebrant).Tapped = true after the next untap step, want false")
	}
}

// The Celebrant another player takes and exerts doesn't untap during that player's next untap step, and does during its controller's, the effect being about the exerter's alone (701.43a).
func TestCombatCelebrantExertedByAnotherPlayerUntapsInItsControllersUntapStep(t *testing.T) {
	t.Parallel()

	s := celebrantStart()
	s.Players[0].Hand = []string{"Act of Treason"}
	s.Battlefield = []engine.Permanent{{Card: "Combat Celebrant", Owner: 1, EnteredUnder: 1}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}}
	g := mustGameAt(t, s)
	celebrant := g.Permanents(1)[0]
	mustCast(t, g, "Act of Treason", model.TargetObject(celebrant))
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: celebrant, Defender: 1, Exert: true})

	mustPassTo(t, g, 4, model.StepUpkeep)

	if mustPermanent(t, g, celebrant).Tapped {
		t.Error("Object(Combat Celebrant).Tapped = true after its controller's untap step, want false")
	}
}

// celebrantStart is a start of player 0's precombat main phase with the creatures on the battlefield.
func celebrantStart(creatures ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
		},
	}
	for _, c := range creatures {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: c})
	}
	return s
}
