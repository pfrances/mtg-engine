package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule508_1_ActivePlayerDeclaresAttackersBeforePriority checks 508.1, 508.2: as the declare attackers step begins, the active player declares attackers,
// a turn-based action that happens before any player receives priority; the active player then receives priority.
func TestRule508_1_ActivePlayerDeclaresAttackersBeforePriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)

	if p, ok := engine.DeclaringPlayer(g); !ok || p != 0 {
		t.Errorf("DeclaringPlayer() as the declare attackers step begins = %d, %t, want 0, true", p, ok)
	}
	if p, ok := engine.PriorityPlayer(g); ok {
		t.Errorf("PriorityPlayer() before attackers are declared = %d, true, want _, false", p)
	}

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 2}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears attacking 2) returned unexpected error: %v", err)
	}

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() after attackers are declared = %d, true, want _, false", p)
	}
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
		t.Errorf("PriorityPlayer() after attackers are declared = %d, %t, want 0, true", p, ok)
	}
}

// TestRule508_1f_AttackingTapsTheCreature checks 508.1f: the active player taps the creatures declared as attackers.
func TestRule508_1f_AttackingTapsTheCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	if tapped, ok := g.IsTapped(bears); !tapped || !ok {
		t.Errorf("IsTapped(Grizzly Bears) after attacking = %t, %t, want true, true", tapped, ok)
	}
}

// TestRule508_1a_OnlyUntappedCreaturesYouControlCanAttack checks 508.1a, 506.3: the active player chooses attackers among the untapped creatures they control, each at most once.
// 508.1: an illegal declaration is undone, so no creature is tapped and the game still waits on the declaration. CanAttack tells the creatures that may attack from the others.
func TestRule508_1a_OnlyUntappedCreaturesYouControlCanAttack(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setup   func(g *engine.Game, bears model.ObjectID) model.ObjectID // returns the creature that may not attack
		wantErr error
		// canAttack is what CanAttack reports of it: whether it may attack, if not along with the Bears.
		canAttack bool
	}{
		{name: "tapped_creature", wantErr: engine.ErrCantAttack, setup: func(g *engine.Game, _ model.ObjectID) model.ObjectID {
			tapped := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.Tap(g, tapped)
			return tapped
		}},
		{name: "noncreature", wantErr: engine.ErrCantAttack, setup: func(g *engine.Game, _ model.ObjectID) model.ObjectID {
			return engine.PutOntoBattlefield(g, 0, "Island")
		}},
		{name: "opponents_creature", wantErr: engine.ErrNoSuchPermanent, setup: func(g *engine.Game, _ model.ObjectID) model.ObjectID {
			return engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
		}},
		{name: "same_creature_twice", wantErr: engine.ErrCantAttack, canAttack: true, setup: func(_ *engine.Game, bears model.ObjectID) model.ObjectID {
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
			attacks := []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: illegal, Defender: 2}}

			if !g.CanAttack(bears) {
				t.Errorf("CanAttack(Grizzly Bears) = false, want true")
			}
			if got := g.CanAttack(illegal); got != tc.canAttack {
				t.Errorf("CanAttack(%s) = %t, want %t", g.Name(illegal), got, tc.canAttack)
			}
			if err := g.DeclareAttackers(0, attacks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareAttackers(0, %+v) error = %v, want %v", attacks, err, tc.wantErr)
			}
			if tapped, _ := g.IsTapped(bears); tapped {
				t.Errorf("IsTapped(Grizzly Bears) after an illegal declaration = true, want false")
			}
			if p, ok := engine.DeclaringPlayer(g); !ok || p != 0 {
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
		defender model.PlayerID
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
			attacks := []model.Attack{{Attacker: bears, Defender: tc.defender}}

			if err := g.DeclareAttackers(0, attacks); !errors.Is(err, engine.ErrNotDefending) {
				t.Errorf("DeclareAttackers(0, %+v) error = %v, want %v", attacks, err, engine.ErrNotDefending)
			}
		})
	}
}

// TestRule509_1_BlockersAreNotDeclaredInTheDeclareAttackersStep checks 508.1, 509.1: while the game waits on player 0 to declare attackers, a declaration of blockers
// by player 0 is refused, and the game still waits on their attackers.
func TestRule509_1_BlockersAreNotDeclaredInTheDeclareAttackersStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)

	if err := g.DeclareBlockers(0, nil); !errors.Is(err, engine.ErrCantDeclareNow) {
		t.Errorf("DeclareBlockers(0, nil) in the declare attackers step error = %v, want %v", err, engine.ErrCantDeclareNow)
	}
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 0 || g.Step() != model.StepDeclareAttackers {
		t.Errorf("DeclaringPlayer() = %d, %t in step %v, want player 0 still declaring attackers", p, ok, g.Step())
	}
}

// TestRule802_4_DefendingPlayersDeclareBlockersInAPNAPOrder checks 509.1, 802.4, 101.4: as the declare blockers step begins, each attacked player declares blockers in APNAP order,
// before any player receives priority; the active player then receives priority (509.2).
func TestRule802_4_DefendingPlayersDeclareBlockersInAPNAPOrder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	attackers := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")}
	for _, p := range []model.PlayerID{1, 2, 3} {
		engine.PutOntoBattlefield(g, p, "Grizzly Bears")
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 3}, model.Attack{Attacker: attackers[1], Defender: 1})
	passAll(t, g)

	if p, ok := engine.DeclaringPlayer(g); !ok || p != 1 {
		t.Fatalf("DeclaringPlayer() as the declare blockers step begins = %d, %t, want 1, true", p, ok)
	}
	if err := g.DeclareBlockers(3, nil); !errors.Is(err, engine.ErrCantDeclareNow) {
		t.Errorf("DeclareBlockers(3, nil) before player 1 declared error = %v, want %v", err, engine.ErrCantDeclareNow)
	}
	mustDeclareBlockers(t, g, 1)
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 3 {
		t.Fatalf("DeclaringPlayer() after player 1 declared = %d, %t, want 3, true: player 2 isn't attacked", p, ok)
	}
	if p, ok := engine.PriorityPlayer(g); ok {
		t.Errorf("PriorityPlayer() before player 3 declared = %d, true, want _, false", p)
	}
	mustDeclareBlockers(t, g, 3)
	if p, ok := engine.PriorityPlayer(g); !ok || p != 0 {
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
		blocks func(g *engine.Game, attackingMe, attackingOther model.ObjectID) []model.Block
	}{
		{name: "tapped_creature", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, attackingMe, _ model.ObjectID) []model.Block {
			tapped := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.Tap(g, tapped)
			return []model.Block{{Blocker: tapped, Attacker: attackingMe}}
		}},
		{name: "noncreature", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, attackingMe, _ model.ObjectID) []model.Block {
			return []model.Block{{Blocker: engine.PutOntoBattlefield(g, 1, "Island"), Attacker: attackingMe}}
		}},
		{name: "another_players_creature", wantErr: engine.ErrNoSuchPermanent, blocks: func(g *engine.Game, attackingMe, _ model.ObjectID) []model.Block {
			return []model.Block{{Blocker: engine.PutOntoBattlefield(g, 2, "Grizzly Bears"), Attacker: attackingMe}}
		}},
		{name: "attacker_of_another_player", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, _, attackingOther model.ObjectID) []model.Block {
			return []model.Block{{Blocker: engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), Attacker: attackingOther}}
		}},
		{name: "one_blocker_twice", wantErr: engine.ErrCantBlock, blocks: func(g *engine.Game, attackingMe, _ model.ObjectID) []model.Block {
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			return []model.Block{{Blocker: blocker, Attacker: attackingMe}, {Blocker: blocker, Attacker: attackingMe}}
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
			mustDeclareAttackers(t, g, model.Attack{Attacker: attackingMe, Defender: 1}, model.Attack{Attacker: attackingOther, Defender: 2})
			passAll(t, g)

			if err := g.DeclareBlockers(1, blocks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %+v) error = %v, want %v", blocks, err, tc.wantErr)
			}
			if p, ok := engine.DeclaringPlayer(g); !ok || p != 1 {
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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1}, model.Attack{Attacker: giant, Defender: 3})
	passAll(t, g) // declare attackers
	passAll(t, g) // declare blockers: nobody could block

	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() = %v, want %v", got, model.StepCombatDamage)
	}
	for p, want := range []int{40, 38, 40, 37} {
		if got := g.Life(model.PlayerID(p)); got != want {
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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: giant, Attacker: bears})
	passAll(t, g)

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

// TestRule510_1c_EachBlockedAttackerDamagesItsOwnBlocker checks 510.1c: of two blocked attackers, each assigns its combat damage to the creature that blocks it, not to the other's blocker:
// the Giant Spider that blocks Hill Giant is dealt 3 damage, and the one that blocks Grizzly Bears 2.
func TestRule510_1c_EachBlockedAttackerDamagesItsOwnBlocker(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant, bears := engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	first, second := engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Giant Spider")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: first, Attacker: giant}, model.Block{Blocker: second, Attacker: bears})
	passAll(t, g) // combat damage

	if got := g.Damage(first); got != 3 {
		t.Errorf("damage on the blocker of Hill Giant = %d, want 3", got)
	}
	if got := g.Damage(second); got != 2 {
		t.Errorf("damage on the blocker of Grizzly Bears = %d, want 2", got)
	}
}

// mirriTheCursed is Mirri the Cursed, which no card of the catalog is yet:
//
//	Flying, first strike, haste
//	Whenever Mirri deals combat damage to a creature, put a +1/+1 counter on Mirri.
func mirriTheCursed() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Mirri the Cursed", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}, Generic: 2}, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Vampire", "Cat"), Power: 3, Toughness: 2,
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordFirstStrike, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.This(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})),
		},
	})
}

// TestRule120_2a_ABlockersDamageIsCombatDamage checks 120.2a, 510.1d, 603.2: the damage a blocking creature deals the creature it blocks is combat damage, as an attacker's is,
// so Mirri the Cursed, which blocks Hill Giant, gets a +1/+1 counter.
func TestRule120_2a_ABlockersDamageIsCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	mirri := engine.PutCardOntoBattlefield(g, 1, mirriTheCursed())
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: mirri, Attacker: giant})
	passAll(t, g) // the first combat damage step, in which Mirri deals its damage
	resolveStack(t, g)

	wantPT(t, g, mirri, 4, 3)
}

// TestRule704_5g_LethalDamageDestroysTheCreature checks 704.5g, 701.8a: a creature with damage marked on it equal to or greater than its toughness is destroyed, put into its owner's graveyard.
func TestRule704_5g_LethalDamageDestroysTheCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: bears, Attacker: giant})
	passAll(t, g)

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
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: first, Attacker: giant}, model.Block{Blocker: second, Attacker: giant})
	passAll(t, g)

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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: giant, Attacker: bears})
	passAll(t, g) // declare blockers
	passAll(t, g) // combat damage
	passAll(t, g) // end of combat
	passAll(t, g) // postcombat main

	if got, ok := damageOn(g, 1, giant); !ok || got != 2 {
		t.Errorf("damageOn(1, Hill Giant) in the end step = %d, %t, want 2, true", got, ok)
	}
	passAll(t, g) // end step, then cleanup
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
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: bears, Attacker: giant})
	mustPassUntil(t, g, 5, model.StepDeclareAttackers) // player 0's next turn
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	mustPassUntil(t, g, 5, model.StepCombatDamage)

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

	passAll(t, g)

	if got := g.Step(); got != model.StepEndOfCombat {
		t.Errorf("Step() after a declare attackers step with no attackers = %v, want %v", got, model.StepEndOfCombat)
	}
}

// TestRule508_8_ADeclaredAttackerThatLeftCombatKeepsTheBlockersAndDamageSteps checks 508.8, 506.4: the Grizzly Bears player 0 attacks with is exiled by Swords to Plowshares in the declare
// attackers step, so no creature is attacking, but one was declared as an attacker: the declare blockers and combat damage steps begin. The next combat, with no creature to declare, skips them.
func TestRule508_8_ADeclaredAttackerThatLeftCombatKeepsTheBlockersAndDamageSteps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustPass(t, g, 0) // player 0, who attacked, passes priority to player 1
	mustCastWith(t, g, 1, "Swords to Plowshares", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorWhite)
	resolveStack(t, g)
	for _, want := range []model.Step{model.StepDeclareBlockers, model.StepCombatDamage, model.StepEndOfCombat} {
		passAll(t, g)
		if got := g.Step(); got != want {
			t.Fatalf("Step() = %v, want %v", got, want)
		}
	}

	mustPassUntil(t, g, 5, model.StepDeclareAttackers) // player 0's next turn, with no creature left to attack with
	passAll(t, g)
	if got := g.Step(); got != model.StepEndOfCombat {
		t.Errorf("Step() after a combat with no attacker declared = %v, want %v", got, model.StepEndOfCombat)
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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustPass(t, g, 0) // player 0
	mustTapForMana(t, g, 1, tomb)
	mustPassUntil(t, g, 1, model.StepCombatDamage)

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
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: bears})
	passAll(t, g)

	if got, want := names(g, g.Graveyard(2)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(2) = %q, want %q", got, want)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want empty", got)
	}
}

// damageOn returns the damage marked on the permanent player p controls; ok is false if they control no such permanent.
func damageOn(g *engine.Game, p model.PlayerID, id model.ObjectID) (damage int, ok bool) {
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
		{name: "unblockable_except_by_flyers_against_reach", attacker: "Silhana Ledgewalker", blockers: []string{"Giant Spider"}},
		{name: "shadow_against_creature_without_it", attacker: "Dauthi Horror", blockers: []string{"Grizzly Bears"}},
		{name: "creature_without_shadow_against_shadow", attacker: "Grizzly Bears", blockers: []string{"Dauthi Horror"}},
		{name: "shadow_against_shadow", attacker: "Dauthi Horror", blockers: []string{"Dauthi Horror"}, wantBlock: true},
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
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			passAll(t, g)

			if p, ok := engine.DeclaringPlayer(g); ok != tc.wantBlock {
				t.Errorf("DeclaringPlayer() with %s attacking player 1, who controls %q = %d, %t, want _, %t", tc.attacker, tc.blockers, p, ok, tc.wantBlock)
			}
		})
	}
}

// TestRule510_1c_CombatDamageChoiceIsCorrected checks the engine's correction of how combat damage is assigned, for a Hill Giant (3/3) blocked by two Giant Spiders (2/4):
// an assignment that doesn't add up to its power is replaced by DefaultChooser's, all 3 to the first,
// and an attacker without trample can't assign any to the player it attacks (510.1c, 702.19b).
func TestRule510_1c_CombatDamageChoiceIsCorrected(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		assigned []int
		want     [2]int
	}{
		{name: "divided", assigned: []int{1, 0, 1}, want: [2]int{1, 2}},
		{name: "too_little", assigned: []int{0, 1}, want: [2]int{3, 0}},
		{name: "too_much", assigned: []int{0, 1, 1, 1}, want: [2]int{3, 0}},
		{name: "to_player_without_trample", assigned: []int{0, 1, 2}, want: [2]int{3, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionAssignDamage || c.Player != 0 || len(c.Options) != 2 {
					t.Errorf("choice = %+v, want player 0's, of damage assigned to 2 blockers", c)
				}
				return tc.assigned
			}})
			attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
			blockers := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Giant Spider")}
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			passAll(t, g)
			mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attacker}, model.Block{Blocker: blockers[1], Attacker: attacker})
			passAll(t, g) // declare blockers

			if got := g.Life(1); got != 40 {
				t.Errorf("Life(1) after combat damage = %d, want 40", got)
			}
			if got := [2]int{g.Damage(blockers[0]), g.Damage(blockers[1])}; got != tc.want {
				t.Errorf("damage on the blocking Giant Spiders = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRule510_1c_AttackerWithoutTrampleDividesDamageFreelyAmongBlockers checks 510.1c: since no damage assignment order is left, a Hill Giant (3/3) blocked by
// two Giant Spiders (2/4) assigns its 3 damage among them as its controller chooses, all to the second one for instance, though the first isn't assigned lethal damage.
func TestRule510_1c_AttackerWithoutTrampleDividesDamageFreelyAmongBlockers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionAssignDamage {
			return nil
		}
		return []int{1, 1, 1}
	}})
	attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	blockers := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Giant Spider")}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attacker}, model.Block{Blocker: blockers[1], Attacker: attacker})
	passAll(t, g) // combat damage

	if got, want := [2]int{g.Damage(blockers[0]), g.Damage(blockers[1])}, [2]int{0, 3}; got != want {
		t.Errorf("damage on the blocking Giant Spiders = %v, want %v", got, want)
	}
}

// TestRule702_19b_TrampleAssignsLethalToEachBlockerBeforeAnyToThePlayer checks 702.19b, 510.1c: a Colossal Dreadmaw (6/6 trample) blocked by two Grizzly Bears (2/2)
// may assign any division that gives each Grizzly Bears lethal damage before it gives any to the player; any other is replaced by DefaultChooser's, 2 to each and 2 to the player.
func TestRule702_19b_TrampleAssignsLethalToEachBlockerBeforeAnyToThePlayer(t *testing.T) {
	t.Parallel()

	// The options are the two Grizzly Bears, then the player.
	tests := []struct {
		name       string
		assigned   []int
		wantDamage [2]int
		wantLife   int
	}{
		{name: "lethal_to_each_then_the_rest_to_the_player", assigned: []int{0, 0, 1, 1, 2, 2}, wantDamage: [2]int{2, 2}, wantLife: 38},
		{name: "more_than_lethal_to_one_blocker", assigned: []int{0, 0, 0, 1, 1, 2}, wantDamage: [2]int{3, 2}, wantLife: 39},
		{name: "everything_to_the_blockers", assigned: []int{0, 0, 0, 0, 1, 1}, wantDamage: [2]int{4, 2}, wantLife: 40},
		{name: "everything_to_one_blocker", assigned: []int{0, 0, 0, 0, 0, 0}, wantDamage: [2]int{6, 0}, wantLife: 40},
		{name: "player_before_lethal_to_the_second_blocker", assigned: []int{0, 0, 1, 2, 2, 2}, wantDamage: [2]int{2, 2}, wantLife: 38},
		{name: "everything_to_the_player", assigned: []int{2, 2, 2, 2, 2, 2}, wantDamage: [2]int{2, 2}, wantLife: 38},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, blockers := mustAssignDamageToTwoGrizzlyBears(t, "Colossal Dreadmaw", nil, tc.assigned)

			if got := g.Life(1); got != tc.wantLife {
				t.Errorf("Life(1) after combat damage = %d, want %d", got, tc.wantLife)
			}
			if got := [2]int{g.Damage(blockers[0]), g.Damage(blockers[1])}; got != tc.wantDamage {
				t.Errorf("damage on the Grizzly Bears = %v, want %v", got, tc.wantDamage)
			}
		})
	}
}

// TestRule702_19b_TrampleWithDeathtouchNeedsOneDamageOnEachBlockerBeforeAnyToThePlayer checks 702.19b, 702.2c: a Hill Giant (3/3) with trample and deathtouch
// blocked by two Grizzly Bears (2/2) has assigned lethal damage to each with 1 damage, so it may assign the other 1 to the player, but not before it has assigned 1 to each.
func TestRule702_19b_TrampleWithDeathtouchNeedsOneDamageOnEachBlockerBeforeAnyToThePlayer(t *testing.T) {
	t.Parallel()

	// The options are the two Grizzly Bears, then the player.
	tests := []struct {
		name       string
		assigned   []int
		wantDamage [2]int
		wantLife   int
	}{
		{name: "one_to_each_then_one_to_the_player", assigned: []int{0, 1, 2}, wantDamage: [2]int{1, 1}, wantLife: 39},
		{name: "player_before_lethal_to_the_second_blocker", assigned: []int{0, 2, 2}, wantDamage: [2]int{1, 1}, wantLife: 39},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, blockers := mustAssignDamageToTwoGrizzlyBears(t, "Hill Giant", []model.Keyword{model.KeywordTrample, model.KeywordDeathtouch}, tc.assigned)

			if got := g.Life(1); got != tc.wantLife {
				t.Errorf("Life(1) after combat damage = %d, want %d", got, tc.wantLife)
			}
			if got := [2]int{g.Damage(blockers[0]), g.Damage(blockers[1])}; got != tc.wantDamage {
				t.Errorf("damage on the Grizzly Bears = %v, want %v", got, tc.wantDamage)
			}
		})
	}
}

// TestRule120_6_TrampleLethalDamageAccountsForDamageAlreadyMarked checks 120.6, 702.19b: a Hill Giant (3/3) with trample and double strike blocked by a Giant Spider (2/4)
// assigns it 3 damage in the first combat damage step; in the second, lethal damage is the 1 left, so assigning all 3 to the player isn't legal and 1 goes to the Giant Spider instead.
func TestRule120_6_TrampleLethalDamageAccountsForDamageAlreadyMarked(t *testing.T) {
	t.Parallel()

	steps := 0
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionAssignDamage {
			return nil
		}
		steps++
		if steps == 1 {
			return nil // 3 to the Giant Spider, which is no lethal damage
		}
		return []int{1, 1, 1} // all 3 to the player
	}})
	attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.GiveUntilEndOfTurn(g, attacker, model.NewKeywordSet(model.KeywordTrample, model.KeywordDoubleStrike))
	blocker := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: attacker})
	passAll(t, g) // first combat damage step
	passAll(t, g) // regular combat damage step

	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) after both combat damage steps = %d, want 38", got)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Giant Spider"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestRule702_19b_ChooseRefusesADivisionThatAssignsTheNonLethalPlayerDamage checks 702.19b: a game that waits for the division of the damage of a Colossal Dreadmaw (6/6 trample)
// blocked by two Grizzly Bears (2/2) refuses all of it assigned to the player, and the choice is still waited for.
func TestRule702_19b_ChooseRefusesADivisionThatAssignsTheNonLethalPlayerDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.Deferring{})
	attacker := engine.PutOntoBattlefield(g, 0, "Colossal Dreadmaw")
	blockers := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attacker}, model.Block{Blocker: blockers[1], Attacker: attacker})
	passAll(t, g) // combat damage
	if c, ok := engine.Waiting(g); !ok || c.Purpose.Action != model.ActionAssignDamage {
		t.Fatalf("Waiting() = %+v, %t, want the division of combat damage", c, ok)
	}

	if err := g.Choose(g.WaitsOn().Player, []int{2, 2, 2, 2, 2, 2}); !errors.Is(err, engine.ErrIllegalChoice) {
		t.Errorf("Choose(all damage to the player) = %v, want %v", err, engine.ErrIllegalChoice)
	}
	if _, ok := engine.Waiting(g); !ok {
		t.Error("Waiting() = false after an illegal choice, want true")
	}
	mustChoose(t, g, 0, 0, 1, 1, 2, 2)
	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) after the legal choice = %d, want 38", got)
	}
}

// TestRule702_19b_DamageToAnotherRecipientIsNotCountedAsLethal checks 702.19b: what a Hill Giant, unblocked, assigns to player 1 isn't assigned to the Grizzly Bears that blocks
// a Colossal Dreadmaw, which must still assign the Bears 2 before it assigns player 1 the other 4.
func TestRule702_19b_DamageToAnotherRecipientIsNotCountedAsLethal(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant, dreadmaw := engine.PutOntoBattlefield(g, 0, "Hill Giant"), engine.PutOntoBattlefield(g, 0, "Colossal Dreadmaw")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1}, model.Attack{Attacker: dreadmaw, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: bears, Attacker: dreadmaw})
	passAll(t, g) // combat damage

	if got := g.Life(1); got != 33 {
		t.Errorf("Life(1) = %d, want 33: 3 from the Giant and 4 from the Dreadmaw", got)
	}
}

// mustAssignDamageToTwoGrizzlyBears has the named creature, given the keywords, attack the next player, be blocked by two Grizzly Bears,
// and assign the options of the indexes as its combat damage, which is then dealt. The options are the two Grizzly Bears, then the player.
func mustAssignDamageToTwoGrizzlyBears(t *testing.T, name string, keywords []model.Keyword, assigned []int) (*engine.Game, []model.ObjectID) {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionAssignDamage {
			return nil
		}
		return assigned
	}})
	attacker := engine.PutOntoBattlefield(g, 0, name)
	if len(keywords) > 0 {
		engine.GiveUntilEndOfTurn(g, attacker, model.NewKeywordSet(keywords...))
	}
	blockers := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attacker}, model.Block{Blocker: blockers[1], Attacker: attacker})
	passAll(t, g) // combat damage
	return g, blockers
}
