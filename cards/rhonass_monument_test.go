package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRhonassMonumentMakesGreenCreatureSpellsCheaperAndPumps checks "Green creature spells you cast cost {1} less to cast." and "target creature you control gets +2/+2 and gains trample".
func TestRhonassMonumentMakesGreenCreatureSpellsCheaperAndPumps(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Gigantosaurus", "Hill Giant"},
		mainPhase([]string{"Grizzly Bears"}, with(append(forests(1), opponents("Gigantosaurus")...), "Rhonas's Monument", "Hill Giant")...))

	mustCastFromHandAndResolve(t, g)

	if got := powerToughness(t, g, "Hill Giant"); got != [2]int{5, 5} {
		t.Errorf("Hill Giant = %v, want 5/5", got)
	}
	if !mustPermanentNamed(t, g, 0, "Hill Giant").Keywords.Has(model.KeywordTrample) {
		t.Error("Hill Giant has no trample")
	}
	if got := mustPermanentNamed(t, g, 1, "Gigantosaurus").Power; got != 10 {
		t.Errorf("an opponent's Gigantosaurus = %d power, want 10", got)
	}
}

// TestRhonassMonumentReducesNoOtherColor checks that only green creature spells cost less.
func TestRhonassMonumentReducesNoOtherColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Youthful Knight"}, with(permanentsNamed("Plains"), "Rhonas's Monument")...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("casting Youthful Knight with one Plains returned no error")
	}
}

// TestRhonassMonumentDoesNothingForAnOpponentsSpells checks "you cast": an opponent's green creature spell costs what it says and pumps nothing.
func TestRhonassMonumentDoesNothingForAnOpponentsSpells(t *testing.T) {
	t.Parallel()

	short := mustGameAt(t, opponentsTurn("Grizzly Bears", []string{"Forest"}, "Rhonas's Monument"))
	if err := short.CastSpell(1, short.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Grizzly Bears) with one Forest returned no error")
	}

	g := mustGameAt(t, opponentsTurn("Grizzly Bears", []string{"Forest", "Forest"}, "Rhonas's Monument", "Hill Giant"))
	mustOpponentCastAndResolve(t, g)
	if got := powerToughness(t, g, "Hill Giant"); got != [2]int{3, 3} {
		t.Errorf("Hill Giant = %v, want 3/3", got)
	}
}
