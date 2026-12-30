package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestDarksteelJuggernautIsAsBigAsTheArtifactsOfItsController checks "Darksteel Juggernaut's power and toughness are each equal to the number of artifacts you control.".
func TestDarksteelJuggernautIsAsBigAsTheArtifactsOfItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Darksteel Juggernaut", "Sol Ring"), theirs("Sol Ring")...)...))

	if got := powerToughness(t, g, "Darksteel Juggernaut"); got != [2]int{2, 2} {
		t.Errorf("Darksteel Juggernaut is %v, want [2 2]", got)
	}
}

// TestDarksteelJuggernautAttacksEachCombat checks "This creature attacks each combat if able.".
func TestDarksteelJuggernautAttacksEachCombat(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Darksteel Juggernaut")...))
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)

	if err := g.DeclareAttackers(0, nil); err == nil {
		t.Error("DeclareAttackers(0, none) returned no error, want the Juggernaut to have to attack")
	}
}
