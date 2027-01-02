package engine_test

// Kellogg, Dangerous Mind: "Sacrifice five Treasures: Gain control of target creature for as long as you control Kellogg" (611.2b).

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
func newKelloggGame(t *testing.T, treasures int) (g *engine.Game, kellogg model.ObjectID, tokens []model.ObjectID, bears model.ObjectID) {
	t.Helper()

	cfg, decks := testConfig(t)
	g = mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	kellogg = engine.PutOntoBattlefield(g, 0, kelloggName)
	for range treasures {
		tokens = append(tokens, engine.PutTokenOntoBattlefield(g, 0, model.TreasureToken()))
	}
	bears = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	return g, kellogg, tokens, bears
}

// kelloggGainsControl is the index of Kellogg's activated ability, after the triggered ability printed before it.
const kelloggGainsControl = 1

// activateKellogg has player 0 activate Kellogg's ability targeting the creature, sacrificing the permanents.
func activateKellogg(g *engine.Game, kellogg, target model.ObjectID, paid []model.ObjectID) error {
	return g.ActivateAbility(0, kellogg, kelloggGainsControl, engine.CastChoices{Targets: oneEach(model.TargetObject(target)), Paid: paid})
}

// mustGainControlWithKellogg has player 0 activate Kellogg's ability by sacrificing the five Treasures, and the ability resolve.
func mustGainControlWithKellogg(t *testing.T, g *engine.Game, kellogg model.ObjectID, tokens []model.ObjectID, target model.ObjectID) {
	t.Helper()

	if err := activateKellogg(g, kellogg, target, tokens); err != nil {
		t.Fatalf("ActivateAbility(0, Kellogg, 0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if !controls(g, 0, target) {
		t.Fatalf("Permanents(0) = %q, want the target stolen", permanentNames(g, 0))
	}
}

// destroyWithHeartlessAct has player 0 cast Heartless Act on the permanent, without letting it resolve.
func destroyWithHeartlessAct(t *testing.T, g *engine.Game, target model.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(target))}, model.ColorBlack, model.ColorBlack)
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
	theirs := engine.PutTokenOntoBattlefield(g, 1, model.TreasureToken())
	for _, tc := range []struct {
		name string
		paid []model.ObjectID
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
	destroyWithHeartlessAct(t, g, bears)
	if err := activateKellogg(g, kellogg, bears, tokens); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Kellogg, 0) with a spell on the stack error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustResolveStack(t, g)
	passAll(t, g) // precombat main
	if got := g.Step(); got != model.StepBeginningOfCombat {
		t.Fatalf("Step() = %v, want %v", got, model.StepBeginningOfCombat)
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
	mustGainControlWithKellogg(t, g, kellogg, tokens, bears)
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}})
	if err == nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears) = nil, want an error: it came under player 0's control this turn")
	}
}

// TestRule611_2b_ControlEndsTheMomentKelloggLeavesTheBattlefield checks 611.2b, 613.1b: as soon as Kellogg dies, in the same phase, with nothing else happening,
// the creature is under its owner's control again.
func TestRule611_2b_ControlEndsTheMomentKelloggLeavesTheBattlefield(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	engine.PutInHand(g, 0, "Heartless Act")
	mustGainControlWithKellogg(t, g, kellogg, tokens, bears)

	destroyWithHeartlessAct(t, g, kellogg)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears while Kellogg is still there", permanentNames(g, 0))
	}
	passAll(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, kelloggName) {
		t.Fatalf("Graveyard(0) = %q, want Kellogg dead", got)
	}
	if !controls(g, 1, bears) || controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Grizzly Bears back with player 1, in the same main phase", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule611_2b_ControlEndsTheMomentKelloggChangesController checks 611.2b, 613.1b: a player who takes Kellogg from its controller with Act of Treason ends the effect,
// which doesn't begin again when Kellogg comes back to its controller at end of turn.
func TestRule611_2b_ControlEndsTheMomentKelloggChangesController(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	mustGainControlWithKellogg(t, g, kellogg, tokens, bears)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears still stolen on the next turn", permanentNames(g, 0))
	}

	castActOfTreason(t, g, 1, kellogg)
	passAll(t, g)

	if !controls(g, 1, kellogg) || !controls(g, 1, bears) {
		t.Fatalf("Permanents(1) = %q, want Kellogg stolen and Grizzly Bears back with player 1 as Kellogg left player 0's control", permanentNames(g, 1))
	}
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	if !controls(g, 0, kellogg) {
		t.Fatalf("Permanents(0) = %q, want Kellogg back with player 0 at end of turn", permanentNames(g, 0))
	}
	if !controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears still player 1's: the effect ended for good", permanentNames(g, 1))
	}
}

// TestRule611_2b_AnEffectThatEndsEndsTheOneWhoseConditionItMadeTrue checks 611.2b: player 1's Kellogg gave them player 0's Chameleon, a copy of another Kellogg, whose ability
// then gave them player 0's Grizzly Bears. As player 1's Kellogg leaves, they no longer control Chameleon, so that the second effect ends at once too.
func TestRule611_2b_AnEffectThatEndsEndsTheOneWhoseConditionItMadeTrue(t *testing.T) {
	t.Parallel()

	var copied model.ObjectID
	cfg, decks := testConfig(t)
	cfg.Chooser = copyChooser(&copied)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	copied = engine.PutOntoBattlefield(g, 0, kelloggName)
	copyOfKellogg := mustEnterChameleon(t, g)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	kellogg := engine.PutOntoBattlefield(g, 1, kelloggName)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	for _, gain := range []struct{ source, target model.ObjectID }{{kellogg, copyOfKellogg}, {copyOfKellogg, bears}} {
		var treasures []model.ObjectID
		for range 5 {
			treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 1, model.TreasureToken()))
		}
		if err := g.ActivateAbility(1, gain.source, kelloggGainsControl, engine.CastChoices{Targets: oneEach(model.TargetObject(gain.target)), Paid: treasures}); err != nil {
			t.Fatalf("ActivateAbility(1, %s) returned unexpected error: %v", g.Name(gain.source), err)
		}
		mustResolveStack(t, g)
		if !controls(g, 1, gain.target) {
			t.Fatalf("Permanents(1) = %q, want %s stolen", permanentNames(g, 1), g.Name(gain.target))
		}
	}

	engine.ExilePermanent(g, kellogg)

	if !controls(g, 0, copyOfKellogg) || !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Chameleon and Grizzly Bears back as player 1's Kellogg left", permanentNames(g, 0))
	}
}

// TestRule611_2b_ControlLastsAsLongAsKelloggStays checks 611.2b: the effect has no duration but its condition, so the creature is still its thief's on the following turns.
func TestRule611_2b_ControlLastsAsLongAsKelloggStays(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	mustGainControlWithKellogg(t, g, kellogg, tokens, bears)

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	if !controls(g, 0, bears) || controls(g, 1, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Grizzly Bears with player 0 two turns later, as Kellogg is still theirs", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule613_7_AControlEffectThatBeganLaterWinsOverKelloggs checks 613.7, 611.2b: the owner of a creature Kellogg's controller gained control of takes it back with Act of Treason
// on their turn, which is the later effect, and it goes back to Kellogg's controller at end of turn, as the condition still holds.
func TestRule613_7_AControlEffectThatBeganLaterWinsOverKelloggs(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	mustGainControlWithKellogg(t, g, kellogg, tokens, bears)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)

	castActOfTreason(t, g, 1, bears)
	passAll(t, g)

	if !controls(g, 1, bears) || controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, Permanents(1) = %q, want Grizzly Bears with player 1 this turn: Act of Treason began after Kellogg's effect", permanentNames(g, 0), permanentNames(g, 1))
	}
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears back with player 0 at end of turn: Kellogg's effect still holds", permanentNames(g, 0))
	}
}

// TestRule506_4_ACreatureThatLeavesKelloggsControlLeavesCombat checks 506.4, 611.2b: an attacking creature Kellogg's controller gained control of (Timeline Culler has haste)
// leaves combat as Kellogg dies, so it deals no combat damage.
func TestRule506_4_ACreatureThatLeavesKelloggsControlLeavesCombat(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, _ := newKelloggGame(t, 5)
	culler := engine.PutOntoBattlefield(g, 1, "Timeline Culler")
	engine.PutInHand(g, 0, "Heartless Act")
	mustGainControlWithKellogg(t, g, kellogg, tokens, culler)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: culler, Defender: 1})

	destroyWithHeartlessAct(t, g, kellogg)
	passAll(t, g)
	if !controls(g, 1, culler) {
		t.Fatalf("Permanents(1) = %q, want Timeline Culler back with player 1", permanentNames(g, 1))
	}
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Timeline Culler left combat and dealt no combat damage", got)
	}
}

// TestRule611_2b_ControlIsNotGainedIfKelloggIsGoneAsTheAbilityResolves checks 611.2b: the condition "you control Kellogg" is false as the ability would begin its effect,
// so it does nothing.
func TestRule611_2b_ControlIsNotGainedIfKelloggIsGoneAsTheAbilityResolves(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 5)
	engine.PutInHand(g, 0, "Heartless Act")
	if err := activateKellogg(g, kellogg, bears, tokens); err != nil {
		t.Fatalf("ActivateAbility(0, Kellogg, 0) returned unexpected error: %v", err)
	}
	destroyWithHeartlessAct(t, g, kellogg)

	passAll(t, g) // Heartless Act resolves
	passAll(t, g) // the ability resolves

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, kelloggName) || len(g.Stack()) != 0 {
		t.Fatalf("Graveyard(0) = %q, Stack() = %q, want Kellogg dead and the stack empty", got, names(g, g.Stack()))
	}
	if !controls(g, 1, bears) || controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Grizzly Bears still with player 1", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule603_2_KelloggCreatesATreasureWhenItAttacks checks 603.2, 702.10b, 111.10a: Kellogg has haste, and whenever it attacks its controller creates a Treasure token.
func TestRule603_2_KelloggCreatesATreasureWhenItAttacks(t *testing.T) {
	t.Parallel()

	g, kellogg, _, _ := newKelloggGame(t, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: kellogg, Defender: 1})
	passAll(t, g) // the trigger resolves

	got := permanentNames(g, 0)
	if !slices.Equal(got, []string{kelloggName, treasureName}) {
		t.Errorf("Permanents(0) = %q, want Kellogg and a Treasure token", got)
	}
}
