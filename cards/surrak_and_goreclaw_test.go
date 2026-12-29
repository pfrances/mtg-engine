package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestSurrakAndGoreclawGrowsAndHastensYourNontokenCreaturesAsTheyEnter checks "Whenever another nontoken creature you control enters", and trample for the others.
func TestSurrakAndGoreclawGrowsAndHastensYourNontokenCreaturesAsTheyEnter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(append(forests(2), opponents("Hill Giant")...), "Surrak and Goreclaw")...))

	mustCastFromHandAndResolve(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("counters on Grizzly Bears = %d, want 1", got)
	}
	if !bears.Keywords.Has(model.KeywordHaste) || !bears.Keywords.Has(model.KeywordTrample) {
		t.Errorf("Grizzly Bears has haste and trample = false, want true")
	}
	if mustPermanentNamed(t, g, 1, "Hill Giant").Keywords.Has(model.KeywordTrample) {
		t.Error("an opponent's Hill Giant has trample")
	}
}

// TestSurrakAndGoreclawPutsNoCounterOnAToken checks "nontoken": the token Beast Within creates gets none.
func TestSurrakAndGoreclawPutsNoCounterOnAToken(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Beast Within"}, with(forests(3), "Surrak and Goreclaw")...))
	forest := mustPermanentNamed(t, g, 0, "Forest").ID

	mustCastAt(t, g, forest)

	if got := mustPermanentNamed(t, g, 0, "Beast Token").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("counters on the token = %d, want 0", got)
	}
}

// TestSurrakAndGoreclawPutsNoCounterOnItselfOrAnOpponentsCreature checks "another" and "you control".
func TestSurrakAndGoreclawPutsNoCounterOnItselfOrAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	itself := mustGameAt(t, mainPhase([]string{"Surrak and Goreclaw"}, forests(6)...))
	mustCastFromHandAndResolve(t, itself)
	if got := mustPermanentNamed(t, itself, 0, "Surrak and Goreclaw").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("counters on Surrak and Goreclaw = %d, want 0", got)
	}

	g := mustGameAt(t, opponentsTurn("Grizzly Bears", []string{"Forest", "Forest"}, "Surrak and Goreclaw"))
	mustOpponentCastAndResolve(t, g)
	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears")
	if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("counters on an opponent's Grizzly Bears = %d, want 0", got)
	}
	if bears.Keywords.Has(model.KeywordHaste) {
		t.Error("an opponent's Grizzly Bears has haste")
	}
}
