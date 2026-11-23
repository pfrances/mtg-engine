package engine_test

import (
	"errors"
	"slices"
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
		defender engine.PlayerID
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
	for _, p := range []engine.PlayerID{1, 2, 3} {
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

// TestRule510_1b_UnblockedAttackerDamagesThePlayerItAttacks checks 510.1a, 510.1b, 510.2, 120.3a: as the combat damage step begins, each unblocked attacking creature
// deals damage equal to its power to the player it attacks, who loses that much life.
func TestRule510_1b_UnblockedAttackerDamagesThePlayerItAttacks(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, giant := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1}, engine.Attack{Attacker: giant, Defender: 3})
	passAll(g) // declare attackers
	passAll(g) // declare blockers: nobody could block

	if got := g.Step(); got != engine.StepCombatDamage {
		t.Fatalf("Step() = %v, want %v", got, engine.StepCombatDamage)
	}
	for p, want := range []int{40, 38, 40, 37} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule510_1c_BlockedAttackerAndBlockerDamageEachOther checks 510.1c, 510.1d, 120.3e: a blocked creature deals its combat damage to the creature blocking it, and not to the player,
// while the blocker deals its damage to the attacker; damage dealt to a creature is marked on it.
func TestRule510_1c_BlockedAttackerAndBlockerDamageEachOther(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: giant, Attacker: bears})
	passAll(g)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) after blocking = %d, want 40", got)
	}
	if got, ok := damageOn(g, 1, giant); !ok || got != 2 {
		t.Errorf("damageOn(1, Hill Giant) = %d, %t, want 2, true", got, ok)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %v, want %v: the blocker dealt 3 damage to it", got, want)
	}
}

// TestRule704_5g_LethalDamageDestroysTheCreature checks 704.5g, 701.8a: a creature with damage marked on it equal to or greater than its toughness is destroyed, put into its owner's graveyard.
func TestRule704_5g_LethalDamageDestroysTheCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: bears, Attacker: giant})
	passAll(g)

	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) names after its Grizzly Bears took 3 damage = %v, want empty", got)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %v, want %v", got, want)
	}
	if got, ok := damageOn(g, 0, giant); !ok || got != 2 {
		t.Errorf("damageOn(0, Hill Giant) = %d, %t, want 2, true", got, ok)
	}
}

// TestRule510_1c_LethalDamageToEachBlockerInTurn checks 510.1c: a creature blocked by several creatures divides its combat damage among them.
// The engine's division (issue #9) assigns lethal damage to each blocker in the order they were declared, and the rest to the last one.
func TestRule510_1c_LethalDamageToEachBlockerInTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	first, second := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: first, Attacker: giant}, engine.Block{Blocker: second, Attacker: giant})
	passAll(g)

	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %v, want %v: the first blocker took lethal damage", got, want)
	}
	if got, ok := damageOn(g, 1, second); !ok || got != 1 {
		t.Errorf("damageOn(1, second Grizzly Bears) = %d, %t, want 1, true", got, ok)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %v, want %v: the blockers dealt 4 damage to it", got, want)
	}
}

// TestRule514_2_DamageWearsOffInCleanup checks 514.2, 120.6: damage marked on a creature stays there until the cleanup step, which removes it.
func TestRule514_2_DamageWearsOffInCleanup(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: giant, Attacker: bears})
	passAll(g) // declare blockers
	passAll(g) // combat damage
	passAll(g) // end of combat
	passAll(g) // postcombat main

	if got, ok := damageOn(g, 1, giant); !ok || got != 2 {
		t.Errorf("damageOn(1, Hill Giant) in the end step = %d, %t, want 2, true", got, ok)
	}
	passAll(g) // end step, then cleanup
	if got, ok := damageOn(g, 1, giant); !ok || got != 0 {
		t.Errorf("damageOn(1, Hill Giant) after cleanup = %d, %t, want 0, true", got, ok)
	}
}

// TestRule511_3_CreaturesLeaveCombatAsItEnds checks 511.3, 509.1h: as the end of combat step ends, creatures are removed from combat,
// so an attacker blocked in one combat isn't still blocked in the next.
func TestRule511_3_CreaturesLeaveCombatAsItEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: bears, Attacker: giant})
	mustPassUntil(t, g, 5, engine.StepDeclareAttackers) // player 0's next turn
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	mustPassUntil(t, g, 5, engine.StepCombatDamage)

	if got := g.Life(1); got != 37 {
		t.Errorf("Life(1) after an unblocked Hill Giant = %d, want 37", got)
	}
}

// TestRule508_8_NoAttackersSkipsBlockersAndDamage checks 508.8, 506.1: if no creatures are declared as attackers, the declare blockers and combat damage steps are skipped.
func TestRule508_8_NoAttackersSkipsBlockersAndDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g)

	passAll(g)

	if got := g.Step(); got != engine.StepEndOfCombat {
		t.Errorf("Step() after a declare attackers step with no attackers = %v, want %v", got, engine.StepEndOfCombat)
	}
}

// TestRule800_4e_NoCombatDamageToAPlayerWhoLeft checks 800.4e: combat damage that would be assigned to a player who has left the game isn't assigned.
// Player 1 leaves during the declare attackers step, after being attacked, by tapping Ancient Tomb at 2 life.
func TestRule800_4e_NoCombatDamageToAPlayerWhoLeft(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	tomb := engine.PutOntoBattlefield(g, 1, "Ancient Tomb")
	engine.SetLife(g, 1, 2)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
	g.PassPriority() // player 0
	mustTapForMana(t, g, 1, tomb)
	mustPassUntil(t, g, 1, engine.StepCombatDamage)

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) after tapping Ancient Tomb at 2 life = false, want true")
	}
	if got := g.Life(1); got != 0 {
		t.Errorf("Life(1) after combat damage = %d, want 0: the Grizzly Bears' damage isn't assigned", got)
	}
}

// TestRule704_5g_DestroyedCreatureGoesToItsOwnersGraveyard checks 704.5g, 701.8a, 404.2: a creature destroyed by lethal damage goes to its owner's graveyard,
// not to the graveyard of the player controlling it.
func TestRule704_5g_DestroyedCreatureGoesToItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	blocker := engine.PutOntoBattlefieldOwnedBy(g, 2, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: bears})
	passAll(g)

	if got, want := names(g, g.Graveyard(2)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(2) = %q, want %q", got, want)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want empty", got)
	}
}

// damageOn returns the damage marked on the permanent player p controls; ok is false if they control no such permanent.
func damageOn(g *engine.Game, p engine.PlayerID, id engine.ObjectID) (dmg int, ok bool) {
	return g.Damage(id), controls(g, p, id)
}

// TestRule509_1b_OnlyPlayersWhoCanBlockDeclareBlockers checks 509.1a, 509.1b, 802.4: an attacked player declares blockers only if they control a creature
// that can legally block one of the creatures attacking them; otherwise the game doesn't wait on them, and the active player receives priority (509.2).
func TestRule509_1b_OnlyPlayersWhoCanBlockDeclareBlockers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		attacker  string
		blockers  []string
		wantBlock bool
	}{
		{name: "flyer_against_ground_creature", attacker: "Serra Angel", blockers: []string{"Grizzly Bears"}},
		{name: "flyer_against_reach", attacker: "Serra Angel", blockers: []string{"Giant Spider"}, wantBlock: true},
		{name: "menace_against_one_creature", attacker: "Boggart Brute", blockers: []string{"Grizzly Bears"}},
		{name: "menace_against_two_creatures", attacker: "Boggart Brute", blockers: []string{"Grizzly Bears", "Grizzly Bears"}, wantBlock: true},
		{name: "unblockable", attacker: "Blighted Agent", blockers: []string{"Giant Spider"}},
		{name: "creature_that_cant_block", attacker: "Grizzly Bears", blockers: []string{"Skrelv, Defector Mite"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attacker := engine.PutOntoBattlefield(g, 0, tc.attacker)
			for _, name := range tc.blockers {
				engine.PutOntoBattlefield(g, 1, name)
			}
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 1})
			passAll(g)

			if p, ok := g.DeclaringPlayer(); ok != tc.wantBlock {
				t.Errorf("DeclaringPlayer() with %s attacking player 1, who controls %q = %d, %t, want _, %t", tc.attacker, tc.blockers, p, ok, tc.wantBlock)
			}
		})
	}
}

// fixedCombatDamageChooser assigns combat damage as it holds, whatever the attacker and its blockers, and chooses everything else as DefaultChooser does.
type fixedCombatDamageChooser struct {
	engine.DefaultChooser

	toBlockers []int
	toPlayer   int
}

func (c fixedCombatDamageChooser) CombatDamage(*engine.Game, engine.ObjectID, []engine.ObjectID, int) (toBlockers []int, toPlayer int) {
	return c.toBlockers, c.toPlayer
}

// TestRule510_1c_CombatDamageChoiceIsCorrected checks the engine's correction of [engine.Chooser.CombatDamage] for a Grizzly Bears (2/2) blocked by Giant Spider (2/4):
// an assignment that doesn't give an amount to each blocker is replaced by DefaultChooser's, so the blocker is dealt 2,
// and an attacker without trample assigns no combat damage to the player it attacks, whatever the chooser says (510.1c, 702.19b).
func TestRule510_1c_CombatDamageChoiceIsCorrected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		chooser     fixedCombatDamageChooser
		wantBlocker int
	}{
		{name: "no_amount_per_blocker", chooser: fixedCombatDamageChooser{toPlayer: 2}, wantBlocker: 2},
		{name: "too_many_amounts", chooser: fixedCombatDamageChooser{toBlockers: []int{1, 1}}, wantBlocker: 2},
		{name: "to_player_without_trample", chooser: fixedCombatDamageChooser{toBlockers: []int{1}, toPlayer: 1}, wantBlocker: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, tc.chooser)
			attacker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, "Giant Spider")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 1})
			passAll(g)
			mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: attacker})
			passAll(g) // declare blockers

			if got := g.Life(1); got != 40 {
				t.Errorf("Life(1) after combat damage = %d, want 40", got)
			}
			if got, ok := damageOn(g, 1, blocker); !ok || got != tc.wantBlocker {
				t.Errorf("damageOn(1, blocking Giant Spider) = %d, %t, want %d, true", got, ok, tc.wantBlocker)
			}
		})
	}
}
