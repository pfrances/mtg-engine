package engine_test

// A creature that gains or loses first strike between the two combat damage steps (702.7c, 510.4): Hope Charm gives it, Dress Down takes it away.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// attackThenCastBetweenDamageSteps has the attackers attack player 1 and plays on to the first combat damage step, where the players have priority once its damage is dealt;
// it then has player 0 cast the spell there, resolves it and plays on to the second.
func attackThenCastBetweenDamageSteps(t *testing.T, g *engine.Game, cast func(), attackers ...model.ObjectID) {
	t.Helper()

	mustReachDeclareAttackers(t, g)
	attacks := make([]engine.Attack, len(attackers))
	for i, id := range attackers {
		attacks[i] = engine.Attack{Attacker: id, Defender: 1}
	}
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 1, model.StepCombatDamage)
	if got := g.DamageStep(); got != engine.DamageStepFirstStrike {
		t.Fatalf("DamageStep() = %v, want %v", got, engine.DamageStepFirstStrike)
	}
	cast()
	for range 3 { // the spell and what it triggers resolve, then the second combat damage step begins and its damage is dealt
		if g.DamageStep() == engine.DamageStepRegular {
			break
		}
		passAll(g)
	}
	if got := g.DamageStep(); got != engine.DamageStepRegular {
		t.Fatalf("DamageStep() = %v, want %v", got, engine.DamageStepRegular)
	}
}

// TestRule702_7c_CreatureThatGainsFirstStrikeAfterTheFirstStepStillDealsDamageInTheSecond checks 702.7c, 510.4: Grizzly Bears didn't deal combat damage in the first step,
// as it had no first strike, and Hope Charm gives it first strike after it; it still deals its damage in the second step, as the creatures that dealt theirs in the first don't.
func TestRule702_7c_CreatureThatGainsFirstStrikeAfterTheFirstStepStillDealsDamageInTheSecond(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight := engine.PutOntoBattlefield(g, 0, "Youthful Knight")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	attackThenCastBetweenDamageSteps(t, g, func() {
		if got := g.Life(1); got != 38 {
			t.Fatalf("Life(1) after the first combat damage step = %d, want 38: only Youthful Knight dealt damage", got)
		}
		mustCastWith(t, g, 0, "Hope Charm", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(bears))}, model.ColorWhite)
	}, knight, bears)

	if !engine.HasKeyword(g, bears, model.KeywordFirstStrike) {
		t.Errorf("Grizzly Bears has no first strike after Hope Charm resolved, want it")
	}
	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) after the second combat damage step = %d, want 36: Grizzly Bears dealt 2 damage though it gained first strike", got)
	}
}

// TestRule702_7c_CreatureThatLosesFirstStrikeAfterDealingDamageInTheFirstStepDealsNoMore checks 702.7c, 510.4: Youthful Knight dealt combat damage in the first step,
// and Dress Down takes its first strike away after it; it doesn't deal combat damage again in the second step, where Grizzly Bears deal theirs.
func TestRule702_7c_CreatureThatLosesFirstStrikeAfterDealingDamageInTheFirstStepDealsNoMore(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight := engine.PutOntoBattlefield(g, 0, "Youthful Knight")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	attackThenCastBetweenDamageSteps(t, g, func() {
		mustCastWith(t, g, 0, "Dress Down", engine.CastChoices{}, model.ColorBlue, model.ColorColorless)
	}, knight, bears)

	if engine.HasKeyword(g, knight, model.KeywordFirstStrike) {
		t.Errorf("Youthful Knight has first strike under Dress Down, want none")
	}
	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) after the second combat damage step = %d, want 36: Youthful Knight dealt 2 damage once and Grizzly Bears 2", got)
	}
}
