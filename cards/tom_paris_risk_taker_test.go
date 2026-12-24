package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTomParisGivesYourCreaturesItsKeywordsUntilEndOfTurn checks "Whenever you draw your second card each turn, creatures you control gain flying, double
// strike, vigilance, and haste until end of turn.".
func TestTomParisGivesYourCreaturesItsKeywordsUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	s := carefulStudyStart("Tom Paris, Risk-Taker", "Grizzly Bears")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	gained := []model.Keyword{model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordVigilance, model.KeywordHaste}
	wantKeywords := func(p model.PlayerID, name string, want bool) {
		t.Helper()

		o := mustPermanentNamed(t, g, p, name)
		for _, k := range gained {
			if o.Keywords.Has(k) != want {
				t.Errorf("%s has %v on turn %d = %t, want %t", name, k, g.Turn(), !want, want)
			}
		}
	}

	mustCastFromHandAndResolve(t, g)

	wantKeywords(0, "Tom Paris, Risk-Taker", true)
	wantKeywords(0, "Grizzly Bears", true)
	wantKeywords(1, "Hill Giant", false)
	mustPassTo(t, g, 4, model.StepUpkeep)
	wantKeywords(0, "Grizzly Bears", false)
}
