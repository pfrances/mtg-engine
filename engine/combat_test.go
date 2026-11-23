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

// TestRule802_4_DefendingPlayersDeclareBlockersInAPNAPOrder checks 509.1, 802.4, 101.4: as the declare blockers step begins, each attacked player declares blockers in APNAP order,
// before any player receives priority; the active player then receives priority (509.2).
func TestRule802_4_DefendingPlayersDeclareBlockersInAPNAPOrder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	attackers := []engine.ObjectID{engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")}
	for _, p := range []int{1, 2, 3} {
		engine.PutOntoBattlefield(g, p, "Grizzly Bears")
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: attackers[0], Defender: 3}, engine.Attack{Attacker: attackers[1], Defender: 1})
	passAll(g)

	if p, ok := g.DeclaringPlayer(); !ok || p != 1 {
		t.Fatalf("DeclaringPlayer() as the declare blockers step begins = %d, %t, want 1, true", p, ok)
	}
	if err := g.DeclareBlockers(3, nil); !errors.Is(err, engine.ErrCantDeclareNow) {
		t.Errorf("DeclareBlockers(3, nil) before player 1 declared error = %v, want %v", err, engine.ErrCantDeclareNow)
	}
	mustDeclareBlockers(t, g, 1)
	if p, ok := g.DeclaringPlayer(); !ok || p != 3 {
		t.Fatalf("DeclaringPlayer() after player 1 declared = %d, %t, want 3, true: player 2 isn't attacked", p, ok)
	}
	if p, ok := g.PriorityPlayer(); ok {
		t.Errorf("PriorityPlayer() before player 3 declared = %d, true, want _, false", p)
	}
	mustDeclareBlockers(t, g, 3)
	if p, ok := g.PriorityPlayer(); !ok || p != 0 {
		t.Errorf("PriorityPlayer() after every defending player declared = %d, %t, want 0, true", p, ok)
	}
}

// TestRule509_1a_BlockersAreUntappedCreaturesBlockingAttackersOfTheirController checks 509.1a, 802.4a: a defending player blocks with untapped creatures they control,
// each blocking one creature attacking that player. 509.1: an illegal declaration is undone, so the game still waits on it.
func TestRule509_1a_BlockersAreUntappedCreaturesBlockingAttackersOfTheirController(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		wantErr error
		// blocks returns the declaration of player 1, who is attacked by one Grizzly Bears while another attacks player 2.
		blocks func(g *engine.Game, attackingMe, attackingOther engine.ObjectID) []engine.Block
	}{
		{name: "tapped_creature", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, attackingMe, _ engine.ObjectID) []engine.Block {
			tapped := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.Tap(g, tapped)
			return []engine.Block{{Blocker: tapped, Attacker: attackingMe}}
		}},
		{name: "noncreature", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, attackingMe, _ engine.ObjectID) []engine.Block {
			return []engine.Block{{Blocker: engine.PutOntoBattlefield(g, 1, "Island"), Attacker: attackingMe}}
		}},
		{name: "another_players_creature", wantErr: engine.ErrNoSuchPermanent, blocks: func(g *engine.Game, attackingMe, _ engine.ObjectID) []engine.Block {
			return []engine.Block{{Blocker: engine.PutOntoBattlefield(g, 2, "Grizzly Bears"), Attacker: attackingMe}}
		}},
		{name: "attacker_of_another_player", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, _, attackingOther engine.ObjectID) []engine.Block {
			return []engine.Block{{Blocker: engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), Attacker: attackingOther}}
		}},
		{name: "one_blocker_twice", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, attackingMe, _ engine.ObjectID) []engine.Block {
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			return []engine.Block{{Blocker: blocker, Attacker: attackingMe}, {Blocker: blocker, Attacker: attackingMe}}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attackingMe, attackingOther := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.PutOntoBattlefield(g, 1, "Grizzly Bears") // so player 1 has a declaration to make
			blocks := tc.blocks(g, attackingMe, attackingOther)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: attackingMe, Defender: 1}, engine.Attack{Attacker: attackingOther, Defender: 2})
			passAll(g)

			if err := g.DeclareBlockers(1, blocks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %+v) error = %v, want %v", blocks, err, tc.wantErr)
			}
			if p, ok := g.DeclaringPlayer(); !ok || p != 1 {
				t.Errorf("DeclaringPlayer() after an illegal declaration = %d, %t, want 1, true", p, ok)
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

// mustDeclareBlockers has the defending player declare the blocks.
func mustDeclareBlockers(t *testing.T, g *engine.Game, p int, blocks ...engine.Block) {
	t.Helper()

	if err := g.DeclareBlockers(p, blocks); err != nil {
		t.Fatalf("DeclareBlockers(%d, %+v) returned unexpected error: %v", p, blocks, err)
	}
}
