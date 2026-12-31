package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const baron = "Baron Strucker, HYDRA Overlord"

// TestBaronStruckerMakesOnlyVillainSpellsCostOneLess checks "Villain spells you cast cost {1} less to cast.".
func TestBaronStruckerMakesOnlyVillainSpellsCostOneLess(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Hill Giant", "Titania, Proud Pummeler"}, with(lands("Mountain", 3), baron)...))

	assertNotCastable(t, g, "Hill Giant")
	mustCast(t, g, "Titania, Proud Pummeler")
}

// TestBaronStruckerHasAnotherVillainConniveOnceEachTurn checks "Whenever another Villain you control enters, you may have it connive. Do this only once
// each turn.": the draw of the connive is the first of each Villain's arrival.
func TestBaronStruckerHasAnotherVillainConniveOnceEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Hill Giant", "Killmonger, Ruthless Usurper", "Titania, Proud Pummeler"}, with(lands("Mountain", 7), baron)...))

	mustCastAndResolve(t, g, "Killmonger, Ruthless Usurper")
	mustCastAndResolve(t, g, "Titania, Proud Pummeler")

	if got := len(g.Graveyard(0)); got != 1 {
		t.Errorf("len(Graveyard(0)) = %d, want 1: one connive's discard", got)
	}
	wantCounters(t, g, "Killmonger, Ruthless Usurper", 1)
}

// TestBaronStruckerDoesNotUseUpTheTurnWhenTheConniveIsDeclined checks the "may" of "you may have it connive".
func TestBaronStruckerDoesNotUseUpTheTurnWhenTheConniveIsDeclined(t *testing.T) {
	t.Parallel()

	chooser := decliner{declined: []model.Action{model.ActionDraw}}
	g := mustGameChoosingAt(t, chooser, mainPhase([]string{"Killmonger, Ruthless Usurper"}, with(lands("Mountain", 2), baron)...))

	mustCastAndResolve(t, g, "Killmonger, Ruthless Usurper")

	if got := len(g.Graveyard(0)); got != 0 {
		t.Errorf("len(Graveyard(0)) = %d, want 0", got)
	}
}

// TestBaronStruckerIgnoresHimselfAndAnOpponentsVillain checks "another Villain you control".
func TestBaronStruckerIgnoresHimselfAndAnOpponentsVillain(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{baron}, lands("Swamp", 3)...))
	mustCastAndResolve(t, g, baron)
	if got := len(g.Graveyard(0)); got != 0 {
		t.Errorf("len(Graveyard(0)) after Baron Strucker enters = %d, want 0", got)
	}

	s := opponentsTurn("Killmonger, Ruthless Usurper", []string{"Mountain", "Mountain", "Mountain"}, baron)
	other := mustGameChoosingAt(t, engine.DefaultChooser{}, s)
	mustOpponentCastAndResolve(t, other)
	if got := len(other.Graveyard(0)) + len(other.Graveyard(1)); got != 0 {
		t.Errorf("cards in graveyards after an opponent's Villain enters = %d, want 0", got)
	}
}

// TestBaronStruckerMakesNoOpponentsVillainSpellCheaper checks "Villain spells you cast".
func TestBaronStruckerMakesNoOpponentsVillainSpellCheaper(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		lands []string
		cast  bool
	}{
		{[]string{"Mountain", "Mountain", "Mountain"}, false},
		{[]string{"Mountain", "Mountain", "Mountain", "Mountain"}, true},
	} {
		g := mustGameAt(t, opponentsTurn("Titania, Proud Pummeler", c.lands, baron))

		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); (err == nil) != c.cast {
			t.Errorf("their Titania with %d Mountains: error = %v, want it cast: %t", len(c.lands), err, c.cast)
		}
	}
}
