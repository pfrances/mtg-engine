package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const herbie = "H.E.R.B.I.E., Lovable Robot"

// TestHerbieSurveilsAtCombatAfterANoncreatureSpell checks "Flying" and "At the beginning of combat on your turn, if you've cast a noncreature spell this turn,
// surveil 1.".
func TestHerbieSurveilsAtCombatAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		spell string
		want  int // cards in the graveyard
	}{{"Opt", 2}, {"Grizzly Bears", 0}} {
		s := mainPhase([]string{c.spell}, with(lands("Island", 1), herbie, "Forest", "Forest")...)
		g := mustGameChoosingAt(t, surveilingAway{}, s)
		mustCastFromHandAndResolve(t, g)

		mustPassTo(t, g, 3, model.StepBeginningOfCombat)
		mustResolveStack(t, g)

		if got := len(g.Graveyard(0)); got != c.want {
			t.Errorf("after %s: cards in the graveyard = %d, want %d", c.spell, got, c.want)
		}
		if !mustPermanentNamed(t, g, 0, herbie).Keywords.Has(model.KeywordFlying) {
			t.Error("H.E.R.B.I.E. doesn't fly")
		}
	}
}

// TestHerbieTapsForColorlessOrPaysForAnyColor checks "{T}: Add {C}." and "{1}, {T}: Add one mana of any color.".
func TestHerbieTapsForColorlessOrPaysForAnyColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mind Stone"}, permanentsNamed(herbie, "Island")...))
	mustCastFromHandAndResolve(t, g)

	g = mustGameAt(t, mainPhase([]string{"Typhoid Rats"}, permanentsNamed(herbie, "Island")...))
	mustCastFromHandAndResolve(t, g)
}

// TestHerbieSurveilsAtNoOpponentsCombat checks "At the beginning of combat on your turn": not on an opponent's, though you cast a noncreature spell during it.
func TestHerbieSurveilsAtNoOpponentsCombat(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Opt"}, permanentsNamed(herbie, "Island")...)
	s.Active = 1
	g := mustGameChoosingAt(t, surveilingAway{}, s)
	mustPass(t, g, 1)
	mustCastFromHandAndResolve(t, g)

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); len(got) != 1 {
		t.Errorf("Graveyard(0) = %q, want only Opt", got)
	}
}

// TestHerbieIgnoresAnOpponentsNoncreatureSpell checks "if you've cast a noncreature spell this turn".
func TestHerbieIgnoresAnOpponentsNoncreatureSpell(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Island"), herbie)...)
	s.Players[1].Hand = []string{"Opt"}
	g := mustGameChoosingAt(t, surveilingAway{}, s)
	mustPass(t, g, 0)
	mustOpponentCastAndResolve(t, g)

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want nothing surveiled", got)
	}
}
