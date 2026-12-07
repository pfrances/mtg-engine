package engine_test

// Kellogg, Dangerous Mind: "Sacrifice five Treasures: Gain control of target creature for as long as you control Kellogg".

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const kelloggName = "Kellogg, Dangerous Mind"

// newKelloggGame starts a two-player game in player 0's first precombat main phase, in which player 0 controls Kellogg and the number of Treasure tokens,
// and player 1 controls a Grizzly Bears.
func newKelloggGame(t *testing.T, treasures int) (g *engine.Game, kellogg engine.ObjectID, tokens []engine.ObjectID, bears engine.ObjectID) {
	t.Helper()

	g = mustNewGameFrom(t, testConfig(t, model.TreasureToken()))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	kellogg = engine.PutOntoBattlefield(g, 0, kelloggName)
	for range treasures {
		tokens = append(tokens, engine.PutTokenOntoBattlefield(g, 0, treasureName))
	}
	bears = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	return g, kellogg, tokens, bears
}

// activateKellogg has player 0 activate Kellogg's ability targeting the creature, sacrificing the permanents.
func activateKellogg(g *engine.Game, kellogg, target engine.ObjectID, paid []engine.ObjectID) error {
	return g.ActivateAbility(0, kellogg, 0, engine.CastChoices{Targets: oneEach(engine.TargetObject(target)), Paid: paid})
}

// mustStealWithKellogg has player 0 activate Kellogg's ability by sacrificing the five Treasures, and the ability resolve.
func mustStealWithKellogg(t *testing.T, g *engine.Game, kellogg engine.ObjectID, tokens []engine.ObjectID, target engine.ObjectID) {
	t.Helper()

	if err := activateKellogg(g, kellogg, target, tokens); err != nil {
		t.Fatalf("ActivateAbility(0, Kellogg, 0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if !controls(g, 0, target) {
		t.Fatalf("Permanents(0) = %q, want the target stolen", permanentNames(g, 0))
	}
}

// killWithHeartlessAct has player 0 cast Heartless Act on the permanent, without letting it resolve.
func killWithHeartlessAct(t *testing.T, g *engine.Game, target engine.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(engine.TargetObject(target))}, engine.ColorBlack, engine.ColorBlack)
}

// TestRule602_2b_KelloggSacrificesFiveTreasuresAsTheCost checks 602.2b, 701.21a: the five Treasures its controller names are sacrificed as the ability is activated,
// before it resolves, and it gives its controller the creature.
func TestRule602_2b_KelloggSacrificesFiveTreasuresAsTheCost(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 6)

	if err := activateKellogg(g, kellogg, bears, tokens[:5]); err != nil {
		t.Fatalf("ActivateAbility(0, Kellogg, 0) returned unexpected error: %v", err)
	}

	if got := permanentNames(g, 0); !slices.Equal(got, []string{kelloggName, treasureName}) || len(g.Stack()) != 1 {
		t.Fatalf("Permanents(0) = %q, Stack() = %q, want Kellogg and one Treasure left, five sacrificed as the cost, and the ability on the stack", got, names(g, g.Stack()))
	}
	mustResolveStack(t, g)
	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule602_2b_KelloggCantBeActivatedWithoutFiveTreasuresNamed checks 602.2b, 118.3: a cost that sacrifices five Treasures can't be paid with four, with six, with
// a permanent that isn't a Treasure, or with a Treasure another player controls, and nothing is sacrificed.
func TestRule602_2b_KelloggCantBeActivatedWithoutFiveTreasuresNamed(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 6)
	theirs := engine.PutTokenOntoBattlefield(g, 1, treasureName)
	for _, tc := range []struct {
		name string
		paid []engine.ObjectID
	}{
		{"four Treasures", tokens[:4]},
		{"six Treasures", tokens},
		{"five with a creature", append(slices.Clone(tokens[:4]), kellogg)},
		{"five with another player's", append(slices.Clone(tokens[:4]), theirs)},
		{"the same one five times", slices.Repeat(tokens[:1], 5)},
	} {
		err := activateKellogg(g, kellogg, bears, tc.paid)
		if !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("ActivateAbility(0, Kellogg, 0) naming %s error = %v, want %v", tc.name, err, engine.ErrIllegalPaid)
		}
	}
	if got := permanentNames(g, 0); len(got) != 7 || len(g.Stack()) != 0 {
		t.Errorf("Permanents(0) = %q, Stack() = %q, want nothing sacrificed and nothing on the stack", got, names(g, g.Stack()))
	}
}

// TestRule602_2b_KelloggCantBeActivatedWithFourTreasures checks 118.3, 601.2h: with only four Treasures the cost can't be paid, and the ability isn't one the player can
// activate now.
func TestRule602_2b_KelloggCantBeActivatedWithFourTreasures(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 4)

	if err := activateKellogg(g, kellogg, bears, tokens); err == nil {
		t.Errorf("ActivateAbility(0, Kellogg, 0) with four Treasures = nil, want an error")
	}
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindActivate && a.Object == kellogg && a.Payable {
			t.Errorf("Actions(0) lists Kellogg's ability as payable with four Treasures: %+v", a)
		}
	}
	if got := permanentNames(g, 0); len(got) != 5 {
		t.Errorf("Permanents(0) = %q, want nothing sacrificed", got)
	}
}

// TestRule602_5d_KelloggCanBeActivatedOnlyAsASorcery checks 602.5d: the ability can't be activated outside a main phase, or while the stack isn't empty.
func TestRule602_5d_KelloggCanBeActivatedOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	engine.PutInHand(g, 0, "Heartless Act")
	killWithHeartlessAct(t, g, bears)
	if err := activateKellogg(g, kellogg, bears, tokens); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Kellogg, 0) with a spell on the stack error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustResolveStack(t, g)
	passAll(g) // precombat main
	if got := g.Step(); got != engine.StepBeginningOfCombat {
		t.Fatalf("Step() = %v, want %v", got, engine.StepBeginningOfCombat)
	}
	if err := activateKellogg(g, kellogg, kellogg, tokens); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Kellogg, 0) in the beginning of combat step error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	if got := permanentNames(g, 0); len(got) != 6 {
		t.Errorf("Permanents(0) = %q, want nothing sacrificed", got)
	}
}

// TestRule302_6_ACreatureKelloggGainsIsSummoningSick checks 613.1b, 302.6: the creature is controlled by Kellogg's controller, who hasn't controlled it since their
// turn began, so it can't attack.
func TestRule302_6_ACreatureKelloggGainsIsSummoningSick(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	mustStealWithKellogg(t, g, kellogg, tokens, bears)
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []engine.Attack{{Attacker: bears, Defender: 1}})
	if err == nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) = nil, want an error: it came under player 0's control this turn")
	}
}

// TestRule603_2_KelloggCreatesATreasureWhenItAttacks checks 603.2, 702.10b, 111.10a: Kellogg has haste, and whenever it attacks its controller creates a Treasure token.
func TestRule603_2_KelloggCreatesATreasureWhenItAttacks(t *testing.T) {
	t.Parallel()

	g, kellogg, _, _ := newKelloggGame(t, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: kellogg, Defender: 1})
	passAll(g) // the trigger resolves

	got := permanentNames(g, 0)
	if !slices.Equal(got, []string{kelloggName, treasureName}) {
		t.Errorf("Permanents(0) = %q, want Kellogg and a Treasure token", got)
	}
}
