package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestWindsOfRathDestroysTheCreaturesThatArentEnchanted checks "Destroy all creatures that aren't enchanted.": an equipped creature isn't enchanted (303.4b, 301.5b).
func TestWindsOfRathDestroysTheCreaturesThatArentEnchanted(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Winds of Rath"},
		append(permanentsNamed("Grizzly Bears", "Hill Giant"),
			append(lands("Plains", 5),
				engine.Permanent{Card: "Holy Mantle", AttachedTo: 1},
				engine.Permanent{Card: "Adaptive Omnitool", AttachedTo: 2})...)...))

	mustCastAndResolve(t, g, "Winds of Rath")

	if countNamed(g, 0, "Grizzly Bears") != 1 {
		t.Errorf("the enchanted Grizzly Bears was destroyed")
	}
	if countNamed(g, 0, "Hill Giant") != 0 {
		t.Errorf("the equipped Hill Giant wasn't destroyed")
	}
}
