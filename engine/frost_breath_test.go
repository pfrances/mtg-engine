package engine_test

// Frost Breath: "Tap up to two target creatures. Those creatures don't untap during their controller's next untap step." (502.3, Frost Titan's ruling of 2010-08-15 by analogy)

import (
	"testing"

	"mtg-engine/engine"
)

// mustCastFrostBreath has player 0 cast Frost Breath on the creatures in their precombat main phase of turn 1, and resolves it.
func mustCastFrostBreath(t *testing.T, g *engine.Game, creatures ...engine.ObjectID) {
	t.Helper()

	targets := make([]engine.Target, len(creatures))
	for i, id := range creatures {
		targets[i] = engine.TargetObject(id)
	}
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	mustCastWith(t, g, 0, "Frost Breath", engine.CastChoices{Targets: [][]engine.Target{targets}}, engine.ColorBlue, engine.ColorColorless, engine.ColorColorless)
	resolveStack(t, g)
}

// TestRule502_3_FrostBreathsCreaturesOfTwoPlayersEachStayTappedThroughTheirOwnControllersNextUntapStep checks 502.3: Frost Breath taps player 1's Hill Giant and player 2's Giant Spider.
// Player 1's untap step in turn 2 uses the effect up for the Giant alone, so the Spider stays tapped through player 2's in turn 3; each untaps in its controller's step after, turns 5 and 6.
func TestRule502_3_FrostBreathsCreaturesOfTwoPlayersEachStayTappedThroughTheirOwnControllersNextUntapStep(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	spider := engine.PutOntoBattlefield(g, 2, "Giant Spider")
	mustCastFrostBreath(t, g, giant, spider)

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)
	wantTapped(t, g, spider, true, "in turn 3")
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
	mustPassUntil(t, g, 6, engine.StepPrecombatMain)
	wantTapped(t, g, spider, false, "in turn 6")
}

// TestRule502_3_FrostBreathsCreaturesOfOnePlayerUntapTogether checks 502.3: Frost Breath taps player 1's Hill Giant and Grizzly Bears, which player 1's untap step in turn 2 keeps tapped
// and uses the whole effect up, so both untap in turn 5.
func TestRule502_3_FrostBreathsCreaturesOfOnePlayerUntapTogether(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastFrostBreath(t, g, giant, bears)
	wantTapped(t, g, giant, true, "after Frost Breath resolved")
	wantTapped(t, g, bears, true, "after Frost Breath resolved")

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	wantTapped(t, g, bears, true, "in turn 2")
	if got := engine.EffectsAbout(g, bears); got != 0 {
		t.Errorf("EffectsAbout(Grizzly Bears) in turn 2 = %d, want 0: its controller's untap step used the effect up", got)
	}
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
	wantTapped(t, g, bears, false, "in turn 5")
}

// TestRule502_3_FrostBreathsCreatureThatChangedControllersStaysTappedThroughItsNewControllersNextUntapStep checks 502.3 as Frost Titan's ruling of 2010-08-15 says of "its controller's next untap step":
// Frost Breath taps player 1's Hill Giant and Grizzly Bears, then player 0 takes the Bears with Control Magic. Player 1's untap step in turn 2 uses the effect up for the Giant,
// which it covers then, and not for the Bears, which player 0 controls: they stay tapped through player 0's untap step in turn 4, and untap in turn 7.
func TestRule502_3_FrostBreathsCreatureThatChangedControllersStaysTappedThroughItsNewControllersNextUntapStep(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastFrostBreath(t, g, giant, bears)
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorBlue, engine.ColorBlue, engine.ColorColorless, engine.ColorColorless)
	resolveStack(t, g)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears under player 0 after Control Magic", permanentNames(g, 0))
	}

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	wantTapped(t, g, bears, true, "in turn 2")
	mustPassUntil(t, g, 4, engine.StepPrecombatMain)
	wantTapped(t, g, bears, true, "in turn 4")
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
	mustPassUntil(t, g, 7, engine.StepPrecombatMain)
	wantTapped(t, g, bears, false, "in turn 7")
}

// TestRule502_3_FrostBreathsCreatureUntappedByTheTimeOfItsControllersUntapStepStillUsesTheEffectUp checks 502.3 as Frost Breath's ruling of 2020-06-23 and Frost Titan's of 2010-08-15 say:
// Frost Breath taps player 1's Hill Giant, which is untapped again before player 1's untap step in turn 2. That step uses the effect up all the same, so the Giant, tapped again in turn 2,
// untaps in turn 5.
func TestRule502_3_FrostBreathsCreatureUntappedByTheTimeOfItsControllersUntapStepStillUsesTheEffectUp(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	spider := engine.PutOntoBattlefield(g, 2, "Giant Spider")
	mustCastFrostBreath(t, g, giant, spider)
	engine.Untap(g, giant)

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	engine.Tap(g, giant)
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 5")
}

// TestRule800_4a_FrostBreathsCreatureReturnsToItsOwnerWhenItsControllerLeavesAndStaysTappedThroughTheirNextUntapStep checks 800.4a and 502.3: Frost Breath taps player 1's Hill Giant
// and player 2's Giant Spider, then player 0 takes the Giant with Control Magic and leaves the game. The Giant goes back to player 1, whose untap step in turn 2 keeps it tapped,
// and player 2's in turn 3 keeps the Spider tapped; each untaps in its controller's step after.
func TestRule800_4a_FrostBreathsCreatureReturnsToItsOwnerWhenItsControllerLeavesAndStaysTappedThroughTheirNextUntapStep(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	spider := engine.PutOntoBattlefield(g, 2, "Giant Spider")
	mustCastFrostBreath(t, g, giant, spider)
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(engine.TargetObject(giant))}, engine.ColorBlue, engine.ColorBlue, engine.ColorColorless, engine.ColorColorless)
	resolveStack(t, g)
	if !controls(g, 0, giant) {
		t.Fatalf("Permanents(0) = %q, want Hill Giant under player 0 after Control Magic", permanentNames(g, 0))
	}
	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)
	if !controls(g, 1, giant) {
		t.Fatalf("Permanents(1) = %q, want Hill Giant back under player 1 once player 0 has left the game", permanentNames(g, 1))
	}

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	wantTapped(t, g, giant, true, "in turn 2")
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)
	wantTapped(t, g, spider, true, "in turn 3")
	mustPassUntil(t, g, 4, engine.StepPrecombatMain)
	wantTapped(t, g, giant, false, "in turn 4")
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	wantTapped(t, g, spider, false, "in turn 5")
}

// TestAnEffectUsedUpForSomeOfItsObjectsIsAboutTheOthersAlone checks the store (#123, 502.3 and Frost Titan's ruling of 2010-08-15 by analogy): once player 1's untap step in turn 2 has used Frost Breath's effect up for the Hill Giant,
// the effect left is about player 2's Giant Spider alone, and none is left once player 2's step in turn 3 has used it up for the Spider.
func TestAnEffectUsedUpForSomeOfItsObjectsIsAboutTheOthersAlone(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	spider := engine.PutOntoBattlefield(g, 2, "Giant Spider")
	mustCastFrostBreath(t, g, giant, spider)

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if got := engine.EffectsAbout(g, giant); got != 0 {
		t.Errorf("EffectsAbout(Hill Giant) in turn 2 = %d, want 0", got)
	}
	if got := engine.EffectsAbout(g, spider); got != 1 {
		t.Errorf("EffectsAbout(Giant Spider) in turn 2 = %d, want 1", got)
	}
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)
	if got := engine.EffectsAbout(g, spider); got != 0 {
		t.Errorf("EffectsAbout(Giant Spider) in turn 3 = %d, want 0", got)
	}
}
