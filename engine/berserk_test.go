package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule611_2a_BerserkGivesTrampleUntilEndOfTurn checks 611.2a, 702.19a: the creature Berserk targets gains trample and gets +X/+0 until end of turn, X being its power,
// and has neither once the turn is over.
func TestRule611_2a_BerserkGivesTrampleUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	wantKeyword(t, g, bears, model.KeywordTrample, false, "Grizzly Bears before Berserk")

	mustCastWith(t, g, 0, "Berserk", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorGreen)
	mustResolveStack(t, g)

	wantKeyword(t, g, bears, model.KeywordTrample, true, "Grizzly Bears after Berserk")
	if got := g.Power(bears); got != 4 {
		t.Errorf("Power of Grizzly Bears after Berserk = %d, want 4", got)
	}
	mustPassUntil(t, g, g.Turn()+1, model.StepPrecombatMain)
	wantKeyword(t, g, bears, model.KeywordTrample, false, "Grizzly Bears the turn after Berserk")
}

// TestRule601_3_BerserkIsCastBeforeTheCombatDamageStep checks 601.3, 506.1: Berserk ("cast this spell only before the combat damage step") is cast as blockers are declared,
// and not in the combat damage step that follows.
func TestRule601_3_BerserkIsCastBeforeTheCombatDamageStep(t *testing.T) {
	t.Parallel()

	for _, step := range []struct {
		step model.Step
		want error
	}{
		{step: model.StepDeclareBlockers},
		{step: model.StepCombatDamage, want: spellcast.ErrProhibited},
	} {
		t.Run(step.step.String(), func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})
			mustPassUntil(t, g, 1, step.step)
			berserk := engine.PutInHand(g, 0, "Berserk")[0]
			engine.AddMana(g, 0, model.ColorGreen)

			err := g.CastSpell(0, berserk, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})

			if !errors.Is(err, step.want) {
				t.Errorf("CastSpell(Berserk) in the %v step = %v, want %v", step.step, err, step.want)
			}
		})
	}
}
