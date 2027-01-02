package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule508_1d_ACreatureThatAttacksIfAbleCantBeLeftOut checks 508.1d: a declaration that leaves out Bloodrock Cyclops, which attacks each combat if able, is illegal,
// and one that declares it alone, the Grizzly Bears staying back, is legal.
func TestRule508_1d_ACreatureThatAttacksIfAbleCantBeLeftOut(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Bloodrock Cyclops"}, engine.Permanent{Card: "Grizzly Bears"}))
	cyclops, bears := model.ObjectID(1), model.ObjectID(2)
	mustReachDeclareAttackers(t, g)

	if !g.MustAttack(cyclops) || g.MustAttack(bears) {
		t.Errorf("MustAttack(Bloodrock Cyclops), MustAttack(Grizzly Bears) = %t, %t, want true, false", g.MustAttack(cyclops), g.MustAttack(bears))
	}
	for _, attacks := range [][]model.Attack{nil, {{Attacker: bears, Defender: 1}}} {
		if err := g.DeclareAttackers(0, attacks); !errors.Is(err, engine.ErrUnobeyedRequirement) {
			t.Errorf("DeclareAttackers(0, %+v) = %v, want ErrUnobeyedRequirement", attacks, err)
		}
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: cyclops, Defender: 1})
}

// TestRule508_1d_ACreatureThatAttacksIfAbleMayAttackAPlaneswalker checks 508.1b, 508.1d: "attacks each combat if able" is obeyed by attacking a planeswalker,
// and the attacks the creature may make are one on each other player in turn order, each followed by their planeswalkers.
func TestRule508_1d_ACreatureThatAttacksIfAbleMayAttackAPlaneswalker(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.Counters{}.With(model.CounterKindLoyalty, 3)}
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Bloodrock Cyclops", Owner: 1, EnteredUnder: 1}, liliana)
	s.Active = 1
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island")})
	s.Battlefield[1].Owner, s.Battlefield[1].EnteredUnder = 0, 0
	cyclops, walker := model.ObjectID(1), model.ObjectID(2)
	g := mustStartAt(t, engine.Config{}, s)
	passAll(t, g)
	passAll(t, g)

	want := []model.Attack{{Attacker: cyclops, Defender: 2}, {Attacker: cyclops, Defender: 0}, {Attacker: cyclops, Defender: 0, Planeswalker: walker}}
	if got := g.AttackOptions(1); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", got, want)
	}
	if got := g.AttackOptions(0); got != nil {
		t.Errorf("AttackOptions(0) = %+v, want none: player 0 declares no attackers", got)
	}
	mustDeclareAttackers(t, g, want[2])
}

// TestRule508_1d_ACreatureThatCantAttackIsAskedNothing checks 508.1a, 508.1d: a Bloodrock Cyclops that is tapped, or summoning sick, can't attack, so a declaration without it is legal.
func TestRule508_1d_ACreatureThatCantAttackIsAskedNothing(t *testing.T) {
	t.Parallel()

	for name, cyclops := range map[string]engine.Permanent{
		"tapped":         {Card: "Bloodrock Cyclops", Tapped: true},
		"summoning_sick": {Card: "Bloodrock Cyclops", SummoningSick: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, cyclops, engine.Permanent{Card: "Grizzly Bears"}))
			mustReachDeclareAttackers(t, g)

			if g.MustAttack(1) {
				t.Error("MustAttack(Bloodrock Cyclops) = true, want false")
			}
			mustDeclareAttackers(t, g)
		})
	}
}

// TestRule508_1d_ARequirementBindsItsControllerAlone checks 508.1d: the Bloodrock Cyclops of the player who isn't attacking asks nothing of the active player.
func TestRule508_1d_ARequirementBindsItsControllerAlone(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Bloodrock Cyclops", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Grizzly Bears"}))
	mustReachDeclareAttackers(t, g)

	if g.MustAttack(1) {
		t.Error("MustAttack(the Cyclops of player 1) = true on player 0's turn, want false")
	}
	mustDeclareAttackers(t, g)
}

// TestRule508_1d_ACreatureThatLostItsRequirementMayStayBack checks 508.1d, 613.1f: Turn to Frog has Bloodrock Cyclops lose all abilities.
func TestRule508_1d_ACreatureThatLostItsRequirementMayStayBack(t *testing.T) {
	t.Parallel()

	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Bloodrock Cyclops"})
	g := mustStartAt(t, engine.Config{}, s)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(1)}}}, model.ColorBlue, model.ColorBlue)
	passAll(t, g)
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g)
}

// TestRule508_1_AttackOptionsAreThoseOfTheCreaturesThatCanAttack checks 508.1, 508.1a, 508.1c: the attacks a player may declare are those of their creatures that can attack,
// a tapped Grizzly Bears and a Wall of Omens having none, and there are none unless the game waits on that player to declare attackers.
func TestRule508_1_AttackOptionsAreThoseOfTheCreaturesThatCanAttack(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Grizzly Bears", Tapped: true},
		engine.Permanent{Card: "Wall of Omens"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}))
	bears := model.ObjectID(1)
	wantNone := func(p model.PlayerID) {
		t.Helper()
		if got := g.AttackOptions(p); got != nil {
			t.Errorf("AttackOptions(%d) at %v = %+v, want none", p, g.Step(), got)
		}
	}
	wantNone(0)
	mustReachDeclareAttackers(t, g)

	want := []model.Attack{{Attacker: bears, Defender: 1}}
	if got := g.AttackOptions(0); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(0) = %+v, want %+v", got, want)
	}
	wantNone(1)
	mustDeclareAttackers(t, g, want...)
	passAll(t, g)
	wantNone(1) // the game waits on player 1 to declare blockers
}

// TestRule508_1b_APlayerWhoLeftTheGameIsNotAttacked checks 508.1b, 800.4a: of the two opponents of player 0, the one who lost the game is no attack's defender.
func TestRule508_1b_APlayerWhoLeftTheGameIsNotAttacked(t *testing.T) {
	t.Parallel()

	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"})
	s.Players = append(s.Players, engine.PlayerStart{Library: engine.NewLibrary("Island")})
	g := mustStartAt(t, engine.Config{}, s)
	mustReachDeclareAttackers(t, g)

	want := []model.Attack{{Attacker: 1, Defender: 1}}
	if got := g.AttackOptions(0); !g.HasLost(2) || !slices.Equal(got, want) {
		t.Errorf("HasLost(2) = %t, AttackOptions(0) = %+v, want true, %+v", g.HasLost(2), got, want)
	}
}
