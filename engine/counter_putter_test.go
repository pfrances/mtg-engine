package engine_test

// Who puts the counters (122.6a) decides which replacement effects apply to them and who orders those (614.1a, 616.1): not the player who gets them, nor the controller of the permanent they are put on.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustContagionEngineWeakensPlayer1 has player 0 cast Contagion Engine, whose enters ability targets player 1 by default and puts a -1/-1 counter on each creature they control, and resolves both.
func mustContagionEngineWeakensPlayer1(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWithFloatingMana(t, g, 0, "Contagion Engine", slices.Repeat([]engine.Color{engine.ColorColorless}, 6)...)
	passAll(g) // Contagion Engine resolves, and its ability triggers
	passAll(g) // the ability resolves
}

// mustVraskasFallPoisonsOpponents has player 0 cast Vraska's Fall, which gives each opponent a poison counter, and resolves it.
func mustVraskasFallPoisonsOpponents(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWithFloatingMana(t, g, 0, "Vraska's Fall", engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)
	passAll(g)
}

// TestRule614_1a_VorinclexDoublesTheCountersItsControllerPutsOnAnOpponentsPermanent checks 614.1a, 122.6a: the player who puts the counters is the controller of the ability
// whose effect puts them, not the controller of the permanent they are put on, so Contagion Engine's -1/-1 counter on a creature of player 1 is doubled with player 0's Vorinclex.
func TestRule614_1a_VorinclexDoublesTheCountersItsControllerPutsOnAnOpponentsPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")

	mustContagionEngineWeakensPlayer1(t, g)

	if got := g.Counters(giant, engine.CounterKindMinusOneMinusOne); got != 2 {
		t.Errorf("Counters(Hill Giant, -1/-1) = %d, want 2", got)
	}
}

// TestRule614_1a_VorinclexDoublesTheCountersItsControllerGivesAnOpponent checks 614.1a, 122.6a: the player who gives the counters is the controller of the spell
// whose effect gives them, not the player who gets them, so Vraska's Fall's poison counter for player 1 is doubled with player 0's Vorinclex.
func TestRule614_1a_VorinclexDoublesTheCountersItsControllerGivesAnOpponent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, vorinclex)

	mustVraskasFallPoisonsOpponents(t, g)

	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2", got)
	}
}

// TestRule701_34a_VorinclexDoublesTheCountersProliferateGivesAnOpponentsPermanent checks 701.34a, 122.6a: the player who proliferates puts the counters, not the controller
// of the permanent, so with their Vorinclex the counter proliferate adds on a creature of player 1 is twice as many.
func TestRule701_34a_VorinclexDoublesTheCountersProliferateGivesAnOpponentsPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionProliferate {
			return nil
		}
		all := make([]int, len(c.Options))
		for i := range all {
			all[i] = i
		}
		return all
	}})
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.PutCounters(g, giant, engine.CounterKindPlusOnePlusOne, 1)

	mustProliferateWithAtraxa(t, g)

	if got := g.Counters(giant, engine.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("Counters(Hill Giant, +1/+1) = %d, want 3", got)
	}
}

// TestRule614_1a_VorinclexScalesEachKindOfCountersOnItsOwn checks 614.1a: a Spacecraft with one charge counter and one +1/+1 counter gets one more of each as its
// controller proliferates, in one event, and with their Vorinclex each kind is twice as many.
func TestRule614_1a_VorinclexScalesEachKindOfCountersOnItsOwn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	frigate := engine.PutOntoBattlefield(g, 0, "Lumen-Class Frigate")
	engine.PutCounters(g, frigate, engine.CounterKindCharge, 1)
	engine.PutCounters(g, frigate, engine.CounterKindPlusOnePlusOne, 1)

	mustProliferateWithAtraxa(t, g)

	for _, kind := range []engine.CounterKind{engine.CounterKindCharge, engine.CounterKindPlusOnePlusOne} {
		if got := g.Counters(frigate, kind); got != 3 {
			t.Errorf("Counters(Lumen-Class Frigate, %v) = %d, want 3", kind, got)
		}
	}
}

// TestRule616_1_TheControllerOfAnOpponentsPermanentOrdersTheCounterReplacements checks 616.1, 122.6: player 0's Contagion Engine puts a -1/-1 counter on Hill Giant of player 1,
// with both players' Vorinclex on the battlefield. Player 1, who controls the creature, chooses the order, not player 0, who puts the counter, and the result follows it.
func TestRule616_1_TheControllerOfAnOpponentsPermanentOrdersTheCounterReplacements(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		ownFirst bool
		want     int
	}{
		{name: "the doubling first", ownFirst: true, want: 1},
		{name: "the halving first", want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var first engine.ObjectID
			var asked []engine.Choice
			g := mustNewGameInMainPhaseWith(t, replacementChooser(&first, &asked))
			own := engine.PutOntoBattlefield(g, 0, vorinclex)
			opponents := engine.PutOntoBattlefield(g, 1, vorinclex)
			first = opponents
			if tc.ownFirst {
				first = own
			}
			giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")

			mustContagionEngineWeakensPlayer1(t, g)

			var forGiant []engine.Choice
			for _, c := range asked {
				if c.Object == giant {
					forGiant = append(forGiant, c)
				}
			}
			if len(forGiant) != 1 || forGiant[0].Player != 1 {
				t.Fatalf("replacement choices for Hill Giant = %+v, want one, made by player 1", forGiant)
			}
			if got := g.Counters(giant, engine.CounterKindMinusOneMinusOne); got != tc.want {
				t.Errorf("Counters(Hill Giant, -1/-1) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule613_1f_VorinclexWithoutAbilitiesReplacesNothing checks 613.1f, 604.2: under Dress Down, which has creatures lose all abilities, Vorinclex's static abilities
// generate no effect, so Vraska's Fall's poison counter for player 1 isn't doubled.
func TestRule613_1f_VorinclexWithoutAbilitiesReplacesNothing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	engine.PutOntoBattlefield(g, 1, "Dress Down")

	mustVraskasFallPoisonsOpponents(t, g)

	if got := g.PoisonCounters(1); got != 1 {
		t.Errorf("PoisonCounters(1) = %d, want 1", got)
	}
}

// TestRule614_1a_VorinclexDoublesTheMinusOneCountersOfAnOpponentsInfect checks 614.1a, 120.3d, 702.90c: the player who puts the -1/-1 counters is the controller of the source
// of infect damage, so the ones that player 1's Glistener Elf puts on a creature of player 0 are twice as many with player 1's Vorinclex.
func TestRule614_1a_VorinclexDoublesTheMinusOneCountersOfAnOpponentsInfect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, vorinclex)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	elf := engine.PutOntoBattlefield(g, 1, "Glistener Elf")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: elf, Attacker: giant})
	mustPassUntil(t, g, 2, engine.StepUpkeep)

	if got := g.Counters(giant, engine.CounterKindMinusOneMinusOne); got != 2 {
		t.Errorf("Counters(Hill Giant, -1/-1) = %d, want 2", got)
	}
}
