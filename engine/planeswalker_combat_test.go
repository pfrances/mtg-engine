package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// attackJace puts Grizzly Bears under player 1's control and Jace Beleren, with the loyalty, under player 0's, and has player 1 reach the declare attackers step of their turn.
func attackJace(t *testing.T, loyalty int) (g *engine.Game, bears, walker engine.ObjectID) {
	t.Helper()

	g = newPlayerGame(t, 1, nil, jaceBeleren(), lightningStrikeCard())
	bears, walker = engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putWalker(g, 0, jace, loyalty)
	mustReachDeclareAttackers(t, g)
	return g, bears, walker
}

// TestRule510_1b_AnUnblockedAttackerDamagesThePlaneswalkerItAttacks checks 506.3, 508.1b, 510.1b, 120.3c: player 1's Grizzly Bears attacks the Jace Beleren player 0 controls, which
// player 0 doesn't block for: the bears' 2 combat damage removes two of Jace's five loyalty counters, and player 0 loses no life.
func TestRule510_1b_AnUnblockedAttackerDamagesThePlaneswalkerItAttacks(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	passAll(g) // declare attackers
	passAll(g) // declare blockers: player 0 has no creature

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 3", got)
	}
	for p, want := range []int{40, 40, 40, 40} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule508_1b_OnlyAPlaneswalkerOfTheDefendingPlayerCanBeAttacked checks 506.3, 508.1b, 802.2: player 1 can't declare an attack on a planeswalker whose controller isn't the defending
// player named, on one they control themselves, or on a permanent that isn't a planeswalker; the declaration is undone.
func TestRule508_1b_OnlyAPlaneswalkerOfTheDefendingPlayerCanBeAttacked(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	mine := putWalker(g, 1, vraska, vraskaLoyalty)
	island := engine.PutOntoBattlefield(g, 0, "Island")
	tests := map[string]engine.Attack{
		"another player's planeswalker": {Attacker: bears, Defender: 2, Planeswalker: walker},
		"the attacker's own":            {Attacker: bears, Defender: 1, Planeswalker: mine},
		"a land":                        {Attacker: bears, Defender: 0, Planeswalker: island},
		"no permanent":                  {Attacker: bears, Defender: 0, Planeswalker: 9999},
	}
	for name, attack := range tests {
		if err := g.DeclareAttackers(1, []engine.Attack{attack}); !errors.Is(err, engine.ErrNotDefending) {
			t.Errorf("DeclareAttackers(1, bears attacking %s) = %v, want %v", name, err, engine.ErrNotDefending)
		}
	}
	if p, ok := g.DeclaringPlayer(); !ok || p != 1 {
		t.Errorf("DeclaringPlayer() = %d, %t, want player 1 still to declare", p, ok)
	}
}

// TestRule509_1a_OnlyTheControllerOfAPlaneswalkerAttackedBlocksItsAttackers checks 508.5, 509.1a, 802.4a: the controller of the planeswalker attacked is the defending player, so
// they declare blockers, and another player can't block its attacker; a Grizzly Bears of player 0 blocking it takes the 2 combat damage in place of Jace Beleren.
func TestRule509_1a_OnlyTheControllerOfAPlaneswalkerAttackedBlocksItsAttackers(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	blocker, bystander := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	passAll(g) // declare attackers
	if p, ok := g.DeclaringPlayer(); !ok || p != 0 {
		t.Fatalf("DeclaringPlayer() = %d, %t, want player 0, the planeswalker's controller, alone", p, ok)
	}

	if err := g.DeclareBlockers(2, []engine.Block{{Blocker: bystander, Attacker: bears}}); !errors.Is(err, engine.ErrCantDeclareNow) {
		t.Errorf("DeclareBlockers(2, their creature blocking an attacker of player 0's planeswalker) = %v, want %v", err, engine.ErrCantDeclareNow)
	}
	mustDeclareBlockers(t, g, 0, engine.Block{Blocker: blocker, Attacker: bears})
	passAll(g) // combat damage

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 5 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 5: its attacker was blocked", got)
	}
	if got := g.Damage(blocker); got != 2 {
		t.Errorf("damage on the blocking Grizzly Bears = %d, want 2", got)
	}
}

// TestRule506_4c_AnAttackerOfAPlaneswalkerThatLeftTheBattlefieldDealsNoCombatDamage checks 506.4c, 510.1b: player 1 attacks Jace Beleren, which leaves the battlefield before combat damage,
// killed by Lightning Strike; the Grizzly Bears keeps attacking, unblocked, and deals its damage to nothing: not to player 0, whose planeswalker it attacked.
func TestRule506_4c_AnAttackerOfAPlaneswalkerThatLeftTheBattlefieldDealsNoCombatDamage(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 3)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	mustCastWith(t, g, 1, lightningStrike, engine.CastChoices{Targets: oneEach(engine.TargetObject(walker))}, engine.ColorColorless, engine.ColorRed)
	resolveStack(t, g)
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Fatalf("Permanents(0) = %q, want Jace Beleren dead with no loyalty", got)
	}
	passAll(g) // declare attackers
	passAll(g) // declare blockers

	if got := g.Step(); got != engine.StepCombatDamage {
		t.Fatalf("Step() = %v, want %v", got, engine.StepCombatDamage)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: the attacker of a planeswalker that left deals no combat damage", got)
	}
}

// TestRule702_19b_TrampleAssignsTheExcessToThePlaneswalkerItAttacks checks 702.19b, 510.1c: Colossal Dreadmaw, a 6/6 with trample, attacks the Jace Beleren player 0 controls and is blocked by
// a Grizzly Bears: it assigns 2 lethal damage to it, and may assign the other 4 to the planeswalker, which loses 4 loyalty counters, but not before the bears is assigned lethal damage.
func TestRule702_19b_TrampleAssignsTheExcessToThePlaneswalkerItAttacks(t *testing.T) {
	t.Parallel()

	assigned := []int{0, 0, 1, 1, 1, 1} // the options are the Grizzly Bears, then the planeswalker
	g := newPlayerGame(t, 1, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionAssignDamage {
			return nil
		}
		return assigned
	}}, jaceBeleren())
	dreadmaw, blocker := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := putWalker(g, 0, jace, 6)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: dreadmaw, Defender: 0, Planeswalker: walker})
	passAll(g) // declare attackers
	mustDeclareBlockers(t, g, 0, engine.Block{Blocker: blocker, Attacker: dreadmaw})
	passAll(g) // combat damage

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 2 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 2", got)
	}
	if got := g.Damage(blocker); got != 2 {
		t.Errorf("damage on the blocking Grizzly Bears = %d, want 2", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

const (
	pocketWalker = "Pocket Walker"
	scout        = "Scout"
)

// pocketWalkerCard is Pocket Walker, which a test puts in the catalog: a planeswalker with mana value 1, which Archmage's Charm can take.
func pocketWalkerCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: pocketWalker, ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types: model.NewTypeSet(model.CardTypePlaneswalker), Loyalty: 4,
	})
}

// scoutCard is Scout, which a test puts in the catalog.
//
// Whenever a creature attacks a planeswalker, its controller loses 1 life.
func scoutCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: scout, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.WheneverThat(model.Each(func(_ model.View, e model.AttackerDeclared) bool {
			_, attacksAnObject := e.Attacked.Object()
			return attacksAnObject
		}), model.DoThat(func(ctx model.Ctx, e model.AttackerDeclared) { ctx.LoseLife(1, e.Player) }))},
	})
}

// TestRule508_1m_AnAttackerIsDeclaredAsAttackingThePlaneswalker checks 508.1m, 508.1b: the creature player 1 declares as an attacker of the Jace Beleren player 0 controls is declared as
// attacking that planeswalker and not player 0, so Scout's ability, which triggers on a creature attacking a planeswalker, has player 1 lose 1 life; it doesn't for an attack on a player.
func TestRule508_1m_AnAttackerIsDeclaredAsAttackingThePlaneswalker(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		attackWalker  bool
		wantLifeOfOne int
	}{
		{name: "a_planeswalker", attackWalker: true, wantLifeOfOne: 39},
		{name: "a_player", attackWalker: false, wantLifeOfOne: 40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, nil, jaceBeleren(), scoutCard())
			engine.PutOntoBattlefield(g, 3, scout)
			bears, walker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putWalker(g, 0, jace, 5)
			mustReachDeclareAttackers(t, g)
			attack := engine.Attack{Attacker: bears, Defender: 0}
			if tc.attackWalker {
				attack.Planeswalker = walker
			}

			mustDeclareAttackers(t, g, attack)
			resolveStack(t, g)

			if got := g.Life(1); got != tc.wantLifeOfOne {
				t.Errorf("Life(1) after attacking %s = %d, want %d", tc.name, got, tc.wantLifeOfOne)
			}
		})
	}
}

// TestRule506_4c_AnAttackerOfAPlaneswalkerThatChangedControllersDealsNoCombatDamage checks 506.4c, 510.1b, 613.1b: player 1 attacks the Pocket Walker player 0 controls; player 2 casts
// Archmage's Charm and gains control of it, so it is no longer a planeswalker the defending player controls, and the Grizzly Bears deals its combat damage to neither it nor player 0.
func TestRule506_4c_AnAttackerOfAPlaneswalkerThatChangedControllersDealsNoCombatDamage(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, pocketWalkerCard())
	bears, walker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putWalker(g, 0, pocketWalker, 4)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	g.PassPriority() // player 1, who attacked, passes priority to player 2
	stealWithCharm(t, g, 2, walker)
	resolveStack(t, g)
	if !controls(g, 2, walker) {
		t.Fatalf("Permanents(2) = %q, want Pocket Walker stolen", permanentNames(g, 2))
	}
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 4 {
		t.Errorf("loyalty counters on Pocket Walker = %d, want 4: it changed controllers, so its attacker deals it no damage", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: the attacker of a planeswalker that changed controllers deals no combat damage", got)
	}
}
