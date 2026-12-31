package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// heraldAttacked is a game in which player 0's Herald of War has attacked once, up to player 0's postcombat main phase, so it has one +1/+1 counter.
func heraldAttacked(t *testing.T, hand0, hand1, battlefield []string) *engine.Game {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Hand: hand0, Library: engine.NewLibrary("Island")}, {Life: 20, Hand: hand1, Library: engine.NewLibrary("Island")}}}
	s.Battlefield = permanentsNamed(append([]string{"Herald of War"}, battlefield...)...)
	for range 4 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1})
	}
	g := mustGameAt(t, s)
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	return g
}

// TestHeraldOfWarMakesAngelAndHumanSpellsItsControllerCastsCheaper checks "Whenever this creature attacks, put a +1/+1 counter on it." and
// "Angel spells and Human spells you cast cost {1} less to cast for each +1/+1 counter on this creature.".
func TestHeraldOfWarMakesAngelAndHumanSpellsItsControllerCastsCheaper(t *testing.T) {
	t.Parallel()

	g := heraldAttacked(t, []string{"Serra Angel", "Thalia, Guardian of Thraben"}, nil, []string{"Plains", "Plains", "Plains", "Plains", "Plains"})
	if herald := mustPermanentNamed(t, g, 0, "Herald of War"); herald.Power != 4 || herald.Toughness != 4 {
		t.Fatalf("Herald of War is %d/%d, want 4/4", herald.Power, herald.Toughness)
	}

	mustCastAndResolve(t, g, "Serra Angel")                 // {3}{W}{W}, with four Plains
	mustCastAndResolve(t, g, "Thalia, Guardian of Thraben") // {1}{W}, with one
}

// TestHeraldOfWarLeavesOtherSpellsAlone checks "Angel spells and Human spells you cast": neither a Bear of its controller nor an opponent's Angel costs less.
func TestHeraldOfWarLeavesOtherSpellsAlone(t *testing.T) {
	t.Parallel()

	g := heraldAttacked(t, []string{"Grizzly Bears"}, []string{"Serra Angel"}, []string{"Forest"})

	if err := g.CastSpell(0, mustInHand(t, g, "Grizzly Bears"), engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, Grizzly Bears) with one Forest = nil error, want one")
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Serra Angel) with four Plains = nil error, want one")
	}
}
