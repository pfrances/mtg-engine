package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const captainAmericaLeader = "Captain America, Team Leader"

// TestCaptainAmericaReadiesAnotherHeroEntering checks "Whenever another Hero you control enters, it gains vigilance and haste until end of turn. Put a +1/+1 counter on
// that Hero and a +1/+1 counter on Captain America.".
func TestCaptainAmericaReadiesAnotherHeroEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Wolfsbane, Highland Hero"}, with(lands("Forest", 2), captainAmericaLeader)...))

	mustCastFromHandAndResolve(t, g)

	hero := mustPermanentNamed(t, g, 0, "Wolfsbane, Highland Hero")
	if !hero.Keywords.Has(model.KeywordVigilance) || !hero.Keywords.Has(model.KeywordHaste) || hero.Power != 3 {
		t.Errorf("Wolfsbane, Highland Hero = power %d, keywords %v, want 3 with vigilance and haste", hero.Power, hero.Keywords)
	}
	if got := powerToughness(t, g, captainAmericaLeader); got != [2]int{4, 4} {
		t.Errorf("Captain America = %v, want [4 4]", got)
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if mustPermanentNamed(t, g, 0, "Wolfsbane, Highland Hero").Keywords.Has(model.KeywordHaste) {
		t.Error("Wolfsbane, Highland Hero still has haste next turn")
	}
}

// TestCaptainAmericaIgnoresWhoIsNoOtherHeroOfYours checks "another Hero you control".
func TestCaptainAmericaIgnoresWhoIsNoOtherHeroOfYours(t *testing.T) {
	t.Parallel()

	for name, s := range map[string]engine.Start{
		"himself":            mainPhase([]string{captainAmericaLeader}, permanentsNamed("Mountain", "Plains", "Island")...),
		"a Bear":             mainPhase([]string{"Grizzly Bears"}, with(lands("Forest", 2), captainAmericaLeader)...),
		"an opponent's Hero": opponentsTurn("Wolfsbane, Highland Hero", []string{"Forest", "Forest"}, captainAmericaLeader),
	} {
		g := mustGameAt(t, s)
		if s.Active == 1 {
			mustOpponentCastAndResolve(t, g)
		} else {
			mustCastFromHandAndResolve(t, g)
		}
		for _, p := range []model.PlayerID{0, 1} {
			for _, id := range g.Permanents(p) {
				if o := mustObject(t, g, id); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
					t.Errorf("%s: %s has a +1/+1 counter", name, o.Name)
				}
			}
		}
	}
}
