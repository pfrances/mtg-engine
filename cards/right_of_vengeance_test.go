package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestRightOfVengeanceDestroysEachCreatureThatDealsCombatDamageToYouThisTurn(t *testing.T) {
	t.Parallel()
	g := mustGameAt(t, rightOfVengeanceStart())
	mustPass(t, g, 1)
	mustCast(t, g, "Right of Vengeance")
	mustResolveStack(t, g)

	mustAttackPlayerZeroWithAll(t, g)

	if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears = %d, want 0", got)
	}
	if got := permanentsCount(g, "Klingon Warrior Token"); got != 2 {
		t.Errorf("Klingon Warrior Tokens = %d, want 2", got)
	}
}

func TestRightOfVengeanceTriggersInEachCombatDamageStepOfTheTurn(t *testing.T) {
	t.Parallel()
	s := rightOfVengeanceStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Youthful Knight", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	mustPass(t, g, 1)
	mustCast(t, g, "Right of Vengeance")
	mustResolveStack(t, g)

	mustAttackPlayerZeroWithAll(t, g) // the Knight strikes first
	mustPassTo(t, g, g.Turn(), model.StepEndOfCombat)

	if got := permanentsCount(g, "Klingon Warrior Token"); got != 3 {
		t.Errorf("Klingon Warrior Tokens = %d, want 3", got)
	}
}

func TestRightOfVengeanceEndsWithTheTurn(t *testing.T) {
	t.Parallel()
	g := mustGameAt(t, rightOfVengeanceStart())
	mustPass(t, g, 1)
	mustCast(t, g, "Right of Vengeance")
	mustResolveStack(t, g)

	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustAttackPlayerZeroWithAll(t, g)

	if got := permanentsCount(g, "Grizzly Bears"); got != 2 {
		t.Errorf("Grizzly Bears = %d, want 2", got)
	}
	if got := permanentsCount(g, "Klingon Warrior Token"); got != 0 {
		t.Errorf("Klingon Warrior Tokens = %d, want 0", got)
	}
}

// TestRightOfVengeanceIgnoresCombatDamageToAnotherPlayer checks "deals combat damage to you".
func TestRightOfVengeanceIgnoresCombatDamageToAnotherPlayer(t *testing.T) {
	t.Parallel()

	start := rightOfVengeanceStart()
	start.Players = append(start.Players, engine.PlayerStart{Life: 20})
	g := mustGameAt(t, start)
	mustPass(t, g, 1)
	mustPass(t, g, 2)
	mustCast(t, g, "Right of Vengeance")
	mustResolveStack(t, g)

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	var attacks []model.Attack
	for _, id := range g.Permanents(1) {
		attacks = append(attacks, model.Attack{Attacker: id, Defender: 2})
	}
	if err := g.DeclareAttackers(1, attacks); err != nil {
		t.Fatalf("DeclareAttackers(1, %+v) returned unexpected error: %v", attacks, err)
	}
	mustPassTo(t, g, g.Turn(), model.StepCombatDamage)
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Grizzly Bears"); got != 2 {
		t.Errorf("Grizzly Bears = %d, want 2", got)
	}
}

// rightOfVengeanceStart is player 1's main phase of turn 4, in which they have priority passed to player 0, who holds Right of Vengeance and the mana to cast it,
// and two Grizzly Bears of player 1 can attack.
func rightOfVengeanceStart() engine.Start {
	return engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Right of Vengeance"}, Library: engine.NewLibrary("Plains", "Plains")},
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	}
}

// mustAttackPlayerZeroWithAll has player 1 attack player 0 with their creatures in this turn, and resolves what combat damage triggers.
func mustAttackPlayerZeroWithAll(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	var attacks []model.Attack
	for _, id := range g.Permanents(1) {
		attacks = append(attacks, model.Attack{Attacker: id, Defender: 0})
	}
	if err := g.DeclareAttackers(1, attacks); err != nil {
		t.Fatalf("DeclareAttackers(1, %+v) returned unexpected error: %v", attacks, err)
	}
	mustPassTo(t, g, g.Turn(), model.StepCombatDamage)
	mustResolveStack(t, g)
}
