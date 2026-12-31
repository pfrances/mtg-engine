package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVibraniumMiningMechCreatesAVibraniumTokenAsItEnters checks "Whenever this Vehicle enters or attacks, create a tapped Vibranium token." as it enters.
func TestVibraniumMiningMechCreatesAVibraniumTokenAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Vibranium Mining Mech"}, lands("Forest", 4)...))

	mustCast(t, g, "Vibranium Mining Mech")
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Vibranium Token"); got != 1 {
		t.Errorf("Vibranium tokens = %d, want 1", got)
	}
}

// TestVibraniumMiningMechCrewedPumpsAndCreatesATokenAsItAttacks checks "Crew 2", "{2}: This Vehicle gets +1/+0 until end of turn." and the attack half of its trigger.
func TestVibraniumMiningMechCrewedPumpsAndCreatesATokenAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Vibranium Mining Mech", "Grizzly Bears", "Forest", "Forest")...))
	mech, bears := g.Permanents(0)[0], g.Permanents(0)[1]
	if err := g.ActivateAbility(0, mech, 3, engine.CastChoices{Paid: []model.ObjectID{bears}}); err != nil {
		t.Fatalf("ActivateAbility(0, Vibranium Mining Mech, crew) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustActivateAndResolve(t, g, "Vibranium Mining Mech", 2)
	mustAttackWithFirstAndResolve(t, g)

	if got := powerToughness(t, g, "Vibranium Mining Mech"); got != [2]int{7, 6} {
		t.Errorf("Vibranium Mining Mech is %v, want [7 6]", got)
	}
	if got := countNamed(g, 0, "Vibranium Token"); got != 1 {
		t.Errorf("Vibranium tokens = %d, want 1", got)
	}
}
