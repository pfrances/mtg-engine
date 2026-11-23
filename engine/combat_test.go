package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

// TestRule508_1_ActivePlayerDeclaresAttackersBeforePriority checks 508.1, 508.2: as the declare attackers step begins, the active player declares attackers,
// a turn-based action that happens before any player receives priority; the active player then receives priority.
func TestRule508_1_ActivePlayerDeclaresAttackersBeforePriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)

	if p, ok := g.DeclaringPlayer(); !ok || p != 0 {
		t.Errorf("DeclaringPlayer() as the declare attackers step begins = %d, %t, want 0, true", p, ok)
	}
	if p, ok := g.PriorityPlayer(); ok {
		t.Errorf("PriorityPlayer() before attackers are declared = %d, true, want _, false", p)
	}

	if err := g.DeclareAttackers(0, []engine.Attack{{Attacker: bears, Defender: 2}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears attacking 2) returned unexpected error: %v", err)
	}

	if p, ok := g.DeclaringPlayer(); ok {
		t.Errorf("DeclaringPlayer() after attackers are declared = %d, true, want _, false", p)
	}
	if p, ok := g.PriorityPlayer(); !ok || p != 0 {
		t.Errorf("PriorityPlayer() after attackers are declared = %d, %t, want 0, true", p, ok)
	}
}

// TestRule508_1f_AttackingTapsTheCreature checks 508.1f: the active player taps the creatures declared as attackers.
func TestRule508_1f_AttackingTapsTheCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})

	if tapped, ok := g.IsTapped(bears); !tapped || !ok {
		t.Errorf("IsTapped(Grizzly Bears) after attacking = %t, %t, want true, true", tapped, ok)
	}
}

// TestRule508_1a_OnlyUntappedCreaturesYouControlCanAttack checks 508.1a, 506.3: the active player chooses attackers among the untapped creatures they control, each at most once.
// 508.1: an illegal declaration is undone, so no creature is tapped and the game still waits on the declaration.
func TestRule508_1a_OnlyUntappedCreaturesYouControlCanAttack(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(g *engine.Game, bears engine.ObjectID) engine.ObjectID // returns the creature that may not attack
		wantErr error
	}{
		{name: "tapped_creature", wantErr: engine.ErrCantAttack, setup: func(g *engine.Game, _ engine.ObjectID) engine.ObjectID {
			tapped := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.Tap(g, tapped)
			return tapped
		}},
		{name: "noncreature", wantErr: engine.ErrCantAttack, setup: func(g *engine.Game, _ engine.ObjectID) engine.ObjectID {
			return engine.PutOntoBattlefield(g, 0, "Island")
		}},
		{name: "opponents_creature", wantErr: engine.ErrNoSuchPermanent, setup: func(g *engine.Game, _ engine.ObjectID) engine.ObjectID {
			return engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		}},
		{name: "same_creature_twice", wantErr: engine.ErrCantAttack, setup: func(_ *engine.Game, bears engine.ObjectID) engine.ObjectID {
			return bears
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			illegal := tc.setup(g, bears)
			mustReachDeclareAttackers(t, g)
			attacks := []engine.Attack{{Attacker: bears, Defender: 1}, {Attacker: illegal, Defender: 2}}

			if err := g.DeclareAttackers(0, attacks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareAttackers(0, %+v) error = %v, want %v", attacks, err, tc.wantErr)
			}
			if tapped, _ := g.IsTapped(bears); tapped {
				t.Errorf("IsTapped(Grizzly Bears) after an illegal declaration = true, want false")
			}
			if p, ok := g.DeclaringPlayer(); !ok || p != 0 {
				t.Errorf("DeclaringPlayer() after an illegal declaration = %d, %t, want 0, true", p, ok)
			}
		})
	}
}

// TestRule802_2_EachAttackerAttacksAnOpponent checks 802.1, 802.2, 508.1b, 800.4a: all of the active player's opponents still in the game are defending players,
// and each attacking creature attacks one of them, never its own controller nor a player who has left the game.
func TestRule802_2_EachAttackerAttacksAnOpponent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		defender int
	}{
		{name: "itself", defender: 0},
		{name: "player_who_left", defender: 3},
		{name: "no_such_player", defender: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.SetLife(g, 3, 0)
			mustReachDeclareAttackers(t, g)
			attacks := []engine.Attack{{Attacker: bears, Defender: tc.defender}}

			if err := g.DeclareAttackers(0, attacks); !errors.Is(err, engine.ErrNotDefending) {
				t.Errorf("DeclareAttackers(0, %+v) error = %v, want %v", attacks, err, engine.ErrNotDefending)
			}
		})
	}
}

// mustReachDeclareAttackers passes priority from the active player's precombat main phase until the declare attackers step begins.
func mustReachDeclareAttackers(t *testing.T, g *engine.Game) {
	t.Helper()

	passAll(g) // precombat main
	passAll(g) // beginning of combat
	if got := g.Step(); got != engine.StepDeclareAttackers {
		t.Fatalf("Step() = %v, want %v", got, engine.StepDeclareAttackers)
	}
}

// mustDeclareAttackers has the active player declare the attacks.
func mustDeclareAttackers(t *testing.T, g *engine.Game, attacks ...engine.Attack) {
	t.Helper()

	if err := g.DeclareAttackers(g.ActivePlayer(), attacks); err != nil {
		t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", g.ActivePlayer(), attacks, err)
	}
}
