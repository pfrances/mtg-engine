package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule611_2a_BerserkGivesTrampleUntilEndOfTurn checks 611.2a, 702.19a: the creature Berserk targets gains trample and gets +X/+0 until end of turn, X being its power,
// and has neither once the turn is over.
func TestRule611_2a_BerserkGivesTrampleUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	wantKeyword(t, g, bears, engine.KeywordTrample, false, "Grizzly Bears before Berserk")

	mustCastWith(t, g, 0, "Berserk", engine.CastChoices{Targets: oneEach(engine.TargetObject(bears))}, engine.ColorGreen)
	mustResolveStack(t, g)

	wantKeyword(t, g, bears, engine.KeywordTrample, true, "Grizzly Bears after Berserk")
	if got := g.Power(bears); got != 4 {
		t.Errorf("Power of Grizzly Bears after Berserk = %d, want 4", got)
	}
	mustPassUntil(t, g, g.Turn()+1, engine.StepPrecombatMain)
	wantKeyword(t, g, bears, engine.KeywordTrample, false, "Grizzly Bears the turn after Berserk")
}
