package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestGraazMakesOtherCreaturesOfItsControllerJuggernauts checks "Other creatures you control have base power and toughness 5/3 and are Juggernauts in addition to
// their other creature types.".
func TestGraazMakesOtherCreaturesOfItsControllerJuggernauts(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Graaz, Unstoppable Juggernaut", "Grizzly Bears"), theirs("Hill Giant")...)...))

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := [2]int{bears.Power, bears.Toughness}; got != [2]int{5, 3} || !bears.Subtypes.Has("Juggernaut") || !bears.Subtypes.Has("Bear") {
		t.Errorf("Grizzly Bears is %v %v, want a 5/3 Bear Juggernaut", got, bears.Subtypes)
	}
	if got := powerToughness(t, g, "Graaz, Unstoppable Juggernaut"); got != [2]int{7, 5} {
		t.Errorf("Graaz is %v, want [7 5]", got)
	}
	giant := mustPermanentNamed(t, g, 1, "Hill Giant")
	if giant.Power != 3 || giant.Subtypes.Has("Juggernaut") {
		t.Errorf("an opponent's Hill Giant has power %d and subtypes %v, want it unchanged", giant.Power, giant.Subtypes)
	}
}

// TestGraazHasTheJuggernautsOfItsControllerAttackAndNotBeBlockedByWalls checks "Juggernauts you control attack each combat if able." and "Juggernauts you control can't
// be blocked by Walls.".
func TestGraazHasTheJuggernautsOfItsControllerAttackAndNotBeBlockedByWalls(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Graaz, Unstoppable Juggernaut", "Grizzly Bears"), theirs("Wall of Omens", "Hill Giant")...)...))
	graaz, bears := mustPermanentNamed(t, g, 0, "Graaz, Unstoppable Juggernaut").ID, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: graaz, Defender: 1}}); err == nil {
		t.Fatal("DeclareAttackers(0, Graaz alone) returned no error, want the Bears to have to attack")
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: graaz, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)

	wall, giant := mustPermanentNamed(t, g, 1, "Wall of Omens").ID, mustPermanentNamed(t, g, 1, "Hill Giant").ID
	for _, attacker := range []model.ObjectID{graaz, bears} {
		if err := g.DeclareBlockers(1, []model.Block{{Blocker: wall, Attacker: attacker}}); err == nil {
			t.Errorf("a Wall blocked %s, want it unable to", mustObject(t, g, attacker).Name)
		}
	}
	mustDeclareBlockers(t, g, model.Block{Blocker: giant, Attacker: bears})
}

// TestGraazLetsAWallBlockAnOpponentsJuggernaut checks "Juggernauts you control".
func TestGraazLetsAWallBlockAnOpponentsJuggernaut(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(permanentsNamed("Graaz, Unstoppable Juggernaut", "Wall of Omens"), theirs("Darksteel Juggernaut")...)...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, s.Turn, model.StepDeclareAttackers)
	juggernaut := g.Permanents(1)[0]
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: juggernaut, Defender: 0})
	mustPassTo(t, g, s.Turn, model.StepDeclareBlockers)

	wall := mustPermanentNamed(t, g, 0, "Wall of Omens").ID
	if err := g.DeclareBlockers(0, []model.Block{{Blocker: wall, Attacker: juggernaut}}); err != nil {
		t.Errorf("DeclareBlockers(0, Wall of Omens) returned unexpected error: %v", err)
	}
}
