package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGraveTitanCreatesTwoZombiesAsItEntersAndAsItAttacks checks "Whenever this creature enters or attacks, create two 2/2 black Zombie creature tokens.".
func TestGraveTitanCreatesTwoZombiesAsItEntersAndAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grave Titan"}, permanentsNamed("Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp")...))

	mustCastAndResolve(t, g, "Grave Titan")

	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Fatalf("player 0 has %d Zombie tokens as Grave Titan enters, want 2", got)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustAttackPlayerOne(t, g, mustPermanentNamed(t, g, 0, "Grave Titan").ID)

	if got := countNamed(g, 0, "Zombie Token"); got != 4 {
		t.Errorf("player 0 has %d Zombie tokens as Grave Titan attacks, want 4", got)
	}
}
