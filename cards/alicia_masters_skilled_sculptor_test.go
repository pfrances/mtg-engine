package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

const alicia = "Alicia Masters, Skilled Sculptor"

// TestAliciaMastersMakesATreasureAtCombatAfterANoncreatureSpell checks "At the beginning of combat on your turn, if you've cast a noncreature spell this turn,
// create a Treasure token.".
func TestAliciaMastersMakesATreasureAtCombatAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		opt  bool
		want int
	}{{true, 1}, {false, 0}} {
		g := mustPassToCombatAfterOpt(t, nil, c.opt, permanentsNamed(alicia)...)

		if got := countNamed(g, 0, "Treasure Token"); got != c.want {
			t.Errorf("Treasures with Opt cast %t = %d, want %d", c.opt, got, c.want)
		}
	}
}

// TestAliciaMastersReturnsCreaturesAtYourEndStep checks "At the beginning of your end step, each player gains control of all creatures they own.".
func TestAliciaMastersReturnsCreaturesAtYourEndStep(t *testing.T) {
	t.Parallel()

	borrowed := []engine.Permanent{{Card: "Grizzly Bears", Owner: 1}, {Card: "Hill Giant", EnteredUnder: 1}}
	g := mustGameAt(t, mainPhase(nil, with(borrowed, alicia)...))

	mustPassToEndStepAndResolve(t, g)

	mustPermanentNamed(t, g, 1, "Grizzly Bears")
	mustPermanentNamed(t, g, 0, "Hill Giant")
}

// TestAliciaMastersReturnsNothingAtAnOpponentsEndStep checks "your end step".
func TestAliciaMastersReturnsNothingAtAnOpponentsEndStep(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with([]engine.Permanent{{Card: "Grizzly Bears", Owner: 1}}, alicia)...)
	s.Active = 1
	g := mustGameAt(t, s)

	mustPassToEndStepAndResolve(t, g)

	mustPermanentNamed(t, g, 0, "Grizzly Bears")
}

// TestAliciaMastersMakesNoTreasureAtAnOpponentsCombat checks "combat on your turn".
func TestAliciaMastersMakesNoTreasureAtAnOpponentsCombat(t *testing.T) {
	t.Parallel()

	g := mustPassToOpponentsCombatAfterOpt(t, permanentsNamed(alicia)...)

	if got := countNamed(g, 0, "Treasure Token"); got != 0 {
		t.Errorf("Treasures = %d, want 0", got)
	}
}
