package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// scourgeStart is player 0's turn with Scourge of the Throne and Hill Giant, the players having these life totals, the others' libraries as large as player 0's.
func scourgeStart(more []engine.Permanent, hand []string, life ...int) engine.Start {
	s := mainPhase(hand, append(permanentsNamed("Scourge of the Throne", "Hill Giant"), more...)...)
	for p, l := range life {
		if p == len(s.Players) {
			s.Players = append(s.Players, engine.PlayerStart{Library: s.Players[1].Library})
		}
		s.Players[p].Life = l
	}
	return s
}

// attackWithScourgeAndGiant has Scourge of the Throne and Hill Giant attack the player.
func attackWithScourgeAndGiant(t *testing.T, g *engine.Game, defender model.PlayerID) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackers(t, g,
		model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Scourge of the Throne").ID, Defender: defender},
		model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: defender})
}

// scourgeState is whether Scourge of the Throne and Hill Giant are tapped, and Scourge's +1/+1 counters, which dethrone puts on it.
func scourgeState(t *testing.T, g *engine.Game) (scourgeTapped, giantTapped bool, counters int) {
	t.Helper()

	scourge := mustPermanentNamed(t, g, 0, "Scourge of the Throne")
	return scourge.Tapped, mustPermanentNamed(t, g, 0, "Hill Giant").Tapped, scourge.Counters.Of(model.CounterKindPlusOnePlusOne)
}

// TestScourgeOfTheThroneUntapsTheAttackersTheFirstTimeItAttacksEachTurn checks "Whenever this creature attacks for the first time each turn, if it's attacking the
// player with the most life or tied for most life, untap all attacking creatures. After this phase, there is an additional combat phase.": not as it attacks in that
// combat, where dethrone still triggers, and again the next turn.
func TestScourgeOfTheThroneUntapsTheAttackersTheFirstTimeItAttacksEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, scourgeStart(nil, nil, 20, 40))
	attackWithScourgeAndGiant(t, g, 1)
	mustResolveStack(t, g)
	if scourge, giant, counters := scourgeState(t, g); scourge || giant || counters != 1 {
		t.Fatalf("after the first attack: tapped %t and %t, %d counters, want both untapped and 1", scourge, giant, counters)
	}

	mustPassTo(t, g, 3, model.StepEndOfCombat)
	attackWithScourgeAndGiant(t, g, 1)
	mustResolveStack(t, g)

	if scourge, giant, counters := scourgeState(t, g); !scourge || !giant || counters != 2 {
		t.Errorf("after the second attack: tapped %t and %t, %d counters, want both tapped and 2", scourge, giant, counters)
	}
	if got := combatsFrom(t, g); got != 1 {
		t.Errorf("combat phases from the second on = %d, want 1", got)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	attackWithScourgeAndGiant(t, g, 1)
	mustResolveStack(t, g)

	if got := combatsFrom(t, g); got != 2 {
		t.Errorf("combat phases the next turn = %d, want 2", got)
	}
}

// TestScourgeOfTheThroneIgnoresALaterAttackOnThePlayerWithTheMostLife checks "for the first time each turn": the first attack was on another player, so the second,
// in the combat Aggravated Assault adds, is not the first though it is on the player with the most life.
func TestScourgeOfTheThroneIgnoresALaterAttackOnThePlayerWithTheMostLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, scourgeStart(permanentsNamed("Aggravated Assault", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain"), nil, 20, 10, 20))
	attackWithScourgeAndGiant(t, g, 1)
	mustResolveStack(t, g)
	if _, _, counters := scourgeState(t, g); counters != 0 {
		t.Fatalf("counters after attacking the player with less life = %d, want 0", counters)
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	mustActivateAssault(t, g)
	mustResolveStack(t, g)
	attackWithScourgeAndGiant(t, g, 2)
	mustResolveStack(t, g)

	if scourge, giant, counters := scourgeState(t, g); !scourge || !giant || counters != 1 {
		t.Errorf("after the second attack: tapped %t and %t, %d counters, want both tapped and dethrone's 1", scourge, giant, counters)
	}
}

// TestScourgeOfTheThroneChecksTheMostLifeAgainAsItResolves checks "if it's attacking the player with the most life" (603.4): its controller gains life with Hope
// Charm before the ability resolves.
func TestScourgeOfTheThroneChecksTheMostLifeAgainAsItResolves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, scourgeStart(permanentsNamed("Plains"), []string{"Hope Charm"}, 20, 20))
	attackWithScourgeAndGiant(t, g, 1)
	if err := g.CastSpell(0, mustInHand(t, g, "Hope Charm"), engine.CastChoices{Modes: []int{1}, Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("CastSpell(0, Hope Charm) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if scourge, giant, _ := scourgeState(t, g); !scourge || !giant {
		t.Errorf("tapped %t and %t, want both tapped: the opponent no longer has the most life", scourge, giant)
	}
	if got := combatsFrom(t, g); got != 1 {
		t.Errorf("combat phases = %d, want 1", got)
	}
}

// TestScourgeOfTheThroneFindsNoMostLifeInAPlayerWhoLeft checks that a player who has left the game isn't "the player with the most life" (800.4): the attacked
// player, who had the most, concedes before the ability resolves.
func TestScourgeOfTheThroneFindsNoMostLifeInAPlayerWhoLeft(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, scourgeStart(nil, nil, 20, 40, 20))
	attackWithScourgeAndGiant(t, g, 1)
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if scourge, giant, _ := scourgeState(t, g); !scourge || !giant {
		t.Errorf("tapped %t and %t, want both tapped: the attacked player left the game", scourge, giant)
	}
	if got := combatsFrom(t, g); got != 1 {
		t.Errorf("combat phases = %d, want 1", got)
	}
}

// TestScourgeOfTheThroneStillWasAttackingOnceItHasLeft checks the "if" clause of a Scourge of the Throne destroyed before its ability resolves, which reads it as it
// last was (608.2h).
func TestScourgeOfTheThroneStillWasAttackingOnceItHasLeft(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, scourgeStart(permanentsNamed("Plains", "Plains"), []string{"Destroy Evil"}, 20, 20))
	attackWithScourgeAndGiant(t, g, 1)
	scourge := mustPermanentNamed(t, g, 0, "Scourge of the Throne").ID
	if err := g.CastSpell(0, mustInHand(t, g, "Destroy Evil"), engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(scourge)}}}); err != nil {
		t.Fatalf("CastSpell(0, Destroy Evil) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if mustPermanentNamed(t, g, 0, "Hill Giant").Tapped {
		t.Error("Hill Giant is tapped, want it untapped")
	}
	if got := combatsFrom(t, g); got != 2 {
		t.Errorf("combat phases = %d, want 2", got)
	}
}

// TestScourgeOfTheThroneIgnoresAnAttackOnAPlaneswalker checks "attacking the player": Elspeth of the player with the most life isn't the player (508.1b).
func TestScourgeOfTheThroneIgnoresAnAttackOnAPlaneswalker(t *testing.T) {
	t.Parallel()

	start := scourgeStart(nil, nil, 20, 20)
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Elspeth, Sun's Champion", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 4)})
	g := mustGameAt(t, start)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{
		Attacker: mustPermanentNamed(t, g, 0, "Scourge of the Throne").ID, Defender: 1, Planeswalker: mustPermanentNamed(t, g, 1, "Elspeth, Sun's Champion").ID,
	})

	if got := len(g.Stack()); got != 0 {
		t.Errorf("abilities on the stack = %d, want none", got)
	}
}
