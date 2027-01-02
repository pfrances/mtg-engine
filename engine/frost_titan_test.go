package engine_test

// Frost Titan: "Whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.
// Whenever this creature enters or attacks, tap target permanent. It doesn't untap during its controller's next untap step." (502.3, 118.12a; 701.43b by analogy)

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// newFrostTitanGame starts a game of three players in which player 0 attacks player 1 on turn 1 with that many Frost Titans, whose triggers target player 1's Hill Giant and have resolved:
// the Giant is tapped, and player 0 has priority in the declare attackers step. It returns the Giant.
func newFrostTitanGame(t *testing.T, titans int) (*engine.Game, model.ObjectID) {
	t.Helper()

	var giant model.ObjectID
	g := newThreePlayerGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if chosen := indexes(c, giant); chosen[0] >= 0 {
			return chosen // the target of each trigger
		}
		return nil
	}})
	giant = engine.PutOntoBattlefield(g, 1, "Hill Giant")
	var attacks []model.Attack
	for range titans {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 0, "Frost Titan"), Defender: 1})
	}
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	for range titans {
		passAll(t, g) // each trigger resolves
	}
	if !isTapped(g, giant) {
		t.Fatalf("IsTapped(Hill Giant) = false after Frost Titan's trigger resolved, want true")
	}
	return g, giant
}

// wantTapped fails the test unless the permanent is tapped, or untapped, as want says.
func wantTapped(t *testing.T, g *engine.Game, id model.ObjectID, want bool, when string) {
	t.Helper()

	if got := isTapped(g, id); got != want {
		t.Errorf("IsTapped(%s) %s = %t, want %t", g.Name(id), when, got, want)
	}
}

// TestRule502_3_FrostTitansTargetDoesntUntapDuringItsControllersNextUntapStepOnly checks 502.3: the Giant that Frost Titan tapped stays tapped in its controller's next untap step, turn 2,
// and untaps in the one after, turn 5.
func TestRule502_3_FrostTitansTargetDoesntUntapDuringItsControllersNextUntapStepOnly(t *testing.T) {
	t.Parallel()

	g, giant := newFrostTitanGame(t, 1)

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
}

// TestRule502_3_TwoFrostTitanEffectsOnOnePermanentEndInTheSameUntapStep checks 502.3: two Frost Titans tap the same Giant, which stays tapped in turn 2 and untaps in turn 5.
// Both effects end in the first untap step, as the effects that keep an exerted permanent from untapping do (701.43b, by analogy): they aren't skip effects, which add up (614.10a).
func TestRule502_3_TwoFrostTitanEffectsOnOnePermanentEndInTheSameUntapStep(t *testing.T) {
	t.Parallel()

	g, giant := newFrostTitanGame(t, 2)

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
}

// TestRule502_3_FrostTitansTargetThatChangedControllersDoesntUntapDuringItsNewControllersNextUntapStep checks 502.3 as the ruling of 2010-08-15 says: player 0 takes the tapped Giant
// with Control Magic in turn 1, so player 1's untap step in turn 2 isn't its controller's, and the Giant stays tapped through it and through player 0's untap step in turn 4,
// the next of its new controller, and untaps in turn 7.
func TestRule502_3_FrostTitansTargetThatChangedControllersDoesntUntapDuringItsNewControllersNextUntapStep(t *testing.T) {
	t.Parallel()

	g, giant := newFrostTitanGame(t, 1)
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(giant))}, model.ColorBlue, model.ColorBlue, model.ColorColorless, model.ColorColorless)
	resolveStack(t, g)
	if !controls(g, 0, giant) {
		t.Fatalf("Permanents(0) = %q, want Hill Giant under player 0 after Control Magic", permanentNames(g, 0))
	}

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	mustPassUntil(t, g, 4, model.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 4")
	mustPassUntil(t, g, 7, model.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 7")
}

// TestRule502_3_FrostTitansEffectIsUsedUpByItsNextUntapStepEvenIfThePermanentIsUntapped checks 502.3 as the ruling of 2010-08-15 says: player 0 untaps the Giant with Act of Treason in turn 1
// and it goes back to player 1 as the turn ends. Player 1's untap step in turn 2 is its controller's next, which uses the effect up though nothing was tapped,
// so the Giant that attacks in turn 2 untaps in turn 5. The attack is legal: control came back at the end of turn 1 (302.6). Frost Titan is tapped, and nothing else can block it.
func TestRule502_3_FrostTitansEffectIsUsedUpByItsNextUntapStepEvenIfThePermanentIsUntapped(t *testing.T) {
	t.Parallel()

	g, giant := newFrostTitanGame(t, 1)
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	castActOfTreason(t, g, 0, giant)
	resolveStack(t, g)
	wantTapped(t, g, giant, false, "after Act of Treason")

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 2")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 0})
	wantTapped(t, g, giant, true, "after attacking in turn 2")

	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
}

// TestRule118_12a_FrostTitanCountersASpellAnOpponentTargetsItWithUnlessItsControllerPaysTwo checks 118.12a, 603.3: player 1 targets Frost Titan with Dismember, paying {1} with their only land
// and both Phyrexian symbols with life, so Frost Titan's trigger asks for {2} that they don't have: Dismember is countered, and the Titan is still a 6/6.
// A Dismember that resolved would leave it a 1/1.
func TestRule118_12a_FrostTitanCountersASpellAnOpponentTargetsItWithUnlessItsControllerPaysTwo(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	titan := engine.PutOntoBattlefield(g, 0, "Frost Titan")
	engine.PutOntoBattlefield(g, 1, "Island")
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustPass(t, g, 0) // player 1 has priority

	mustCastWith(t, g, 1, "Dismember", engine.CastChoices{Targets: oneEach(model.TargetObject(titan))})
	resolveStack(t, g)

	if !controls(g, 0, titan) {
		t.Fatalf("Permanents(0) = %q, want Frost Titan on the battlefield", permanentNames(g, 0))
	}
	wantPower(t, g, titan, 6, 6, "Frost Titan after Dismember was countered")
}

// TestRule118_12a_FrostTitanDoesntCounterASpellItsControllerTargetsItWith checks 118.12a, 603.3: Frost Titan's trigger is for a spell or ability an opponent controls, so Supernatural Stamina,
// which player 0 casts on their own Frost Titan with no mana to spare, isn't countered: the Titan is an 8/6 afterwards.
func TestRule118_12a_FrostTitanDoesntCounterASpellItsControllerTargetsItWith(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	titan := engine.PutOntoBattlefield(g, 0, "Frost Titan")
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, "Supernatural Stamina", engine.CastChoices{Targets: oneEach(model.TargetObject(titan))}, B)
	resolveStack(t, g)

	wantPower(t, g, titan, 8, 6, "Frost Titan after Supernatural Stamina")
}

// TestRule502_3_FrostTitanTapsAPermanentAsItEnters checks 502.3: Frost Titan's trigger for entering the battlefield, not only the one for attacking, taps player 1's Hill Giant,
// which doesn't untap in turn 2.
func TestRule502_3_FrostTitanTapsAPermanentAsItEnters(t *testing.T) {
	t.Parallel()

	var giant model.ObjectID
	g := newThreePlayerGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if chosen := indexes(c, giant); chosen[0] >= 0 {
			return chosen // the target of the trigger
		}
		return nil
	}})
	giant = engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, "Frost Titan", engine.CastChoices{}, model.ColorBlue, model.ColorBlue, model.ColorColorless, model.ColorColorless, model.ColorColorless, model.ColorColorless)
	resolveStack(t, g)

	wantTapped(t, g, giant, true, "after Frost Titan entered")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
}
