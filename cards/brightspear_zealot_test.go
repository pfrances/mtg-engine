package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBrightspearZealotGetsPlusTwoPowerFromTheSecondSpellOfTheTurn checks "This creature gets +2/+0 as long as you've cast two or more spells this turn.": the answer
// changes as the second spell is cast (601.2i, 611.3a), and again with the next turn.
func TestBrightspearZealotGetsPlusTwoPowerFromTheSecondSpellOfTheTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears", "Grizzly Bears"}, with(forests(4), "Brightspear Zealot")...))
	mustCastAndResolve(t, g, "Grizzly Bears")
	if got := powerToughness(t, g, "Brightspear Zealot"); got != [2]int{2, 4} {
		t.Fatalf("Brightspear Zealot after one spell = %v, want 2/4", got)
	}

	mustCast(t, g, "Grizzly Bears")

	if got := powerToughness(t, g, "Brightspear Zealot"); got != [2]int{4, 4} {
		t.Errorf("Brightspear Zealot after two spells = %v, want 4/4", got)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := powerToughness(t, g, "Brightspear Zealot"); got != [2]int{2, 4} {
		t.Errorf("Brightspear Zealot the next turn = %v, want 2/4", got)
	}
}

// TestBrightspearZealotCountsYourSpellsAlone checks "you've cast": an opponent's two spells give it nothing.
func TestBrightspearZealotCountsYourSpellsAlone(t *testing.T) {
	t.Parallel()

	start := opponentsTurn("Grizzly Bears", []string{"Forest", "Forest", "Forest", "Forest"}, "Brightspear Zealot")
	start.Players[1].Hand = append(start.Players[1].Hand, "Grizzly Bears")
	g := mustGameAt(t, start)

	for range 2 {
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
	}

	if got := powerToughness(t, g, "Brightspear Zealot"); got != [2]int{2, 4} {
		t.Errorf("Brightspear Zealot after an opponent's two spells = %v, want 2/4", got)
	}
}
