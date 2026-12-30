package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// vitalityStart is player 0's main phase with that much life and an Angel of Vitality, the card in hand and the lands to cast it.
func vitalityStart(life int, card string, lands ...string) engine.Start {
	s := mainPhase([]string{card}, permanentsNamed(append([]string{"Angel of Vitality"}, lands...)...)...)
	s.Players[0].Life = life
	return s
}

// TestAngelOfVitalityGainsOneMoreLifeAndGrowsAtTwentyFive checks "If you would gain life, you gain that much life plus 1 instead." and "This creature gets +2/+2 as
// long as you have 25 or more life.": the answer changes with the life gained (611.3a).
func TestAngelOfVitalityGainsOneMoreLifeAndGrowsAtTwentyFive(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, vitalityStart(22, "Radiant Fountain"))
	if got := powerToughness(t, g, "Angel of Vitality"); got != [2]int{2, 2} {
		t.Fatalf("Angel of Vitality at 22 life = %v, want 2/2", got)
	}

	mustPlayLandAndResolve(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 25 {
		t.Errorf("life after gaining 2 = %d, want 25", got)
	}
	if got := powerToughness(t, g, "Angel of Vitality"); got != [2]int{4, 4} {
		t.Errorf("Angel of Vitality at 25 life = %v, want 4/4", got)
	}
}

// TestAngelOfVitalityShrinksBelowTwentyFiveLife checks the bonus ends as life is lost.
func TestAngelOfVitalityShrinksBelowTwentyFiveLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, vitalityStart(26, "Sign in Blood", "Swamp", "Swamp"))
	if got := powerToughness(t, g, "Angel of Vitality"); got != [2]int{4, 4} {
		t.Fatalf("Angel of Vitality at 26 life = %v, want 4/4", got)
	}

	mustCast(t, g, "Sign in Blood", model.TargetPlayer(0))
	mustResolveStack(t, g)

	if got := powerToughness(t, g, "Angel of Vitality"); got != [2]int{2, 2} {
		t.Errorf("Angel of Vitality at 24 life = %v, want 2/2", got)
	}
}

// TestAngelOfVitalityLeavesAnOpponentsLifeAlone checks "you": an opponent's gain is what it is, and their life doesn't raise the Angel.
func TestAngelOfVitalityLeavesAnOpponentsLifeAlone(t *testing.T) {
	t.Parallel()

	start := opponentsTurn("Radiant Fountain", nil, "Angel of Vitality")
	start.Players[1].Life = 30
	g := mustGameAt(t, start)

	if _, err := g.PlayLand(1, g.Hand(1)[0]); err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 32 {
		t.Errorf("the opponent's life after gaining 2 = %d, want 32", got)
	}
	if got := powerToughness(t, g, "Angel of Vitality"); got != [2]int{2, 2} {
		t.Errorf("Angel of Vitality with an opponent at 32 life = %v, want 2/2", got)
	}
}
