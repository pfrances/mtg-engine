package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestSomberwaldAlphaGivesPlusOnePlusOneToYourCreatureThatBecomesBlocked(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears", "Somberwald Alpha"}, []string{"Hill Giant"})
	mustDeclareBlockers(t, g, engine.Block{Blocker: blockers[0], Attacker: attackers[0]})
	mustResolveStack(t, g)

	if o, _ := g.Object(attackers[0]); o.Power != 3 || o.Toughness != 3 {
		t.Errorf("Grizzly Bears is %d/%d, want 3/3", o.Power, o.Toughness)
	}
}

func TestSomberwaldAlphaGivesTrampleToACreatureYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Somberwald Alpha"}, {Card: "Forest"}, {Card: "Forest"}},
	})
	alpha := g.Permanents(0)[0]
	for _, forest := range g.Permanents(0)[1:] {
		if err := g.TapForMana(0, forest, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, %d) returned unexpected error: %v", forest, err)
		}
	}
	if err := g.ActivateAbility(0, alpha, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(alpha)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, %d, 1) returned unexpected error: %v", alpha, err)
	}
	mustResolveStack(t, g)

	if o, _ := g.Object(alpha); !o.Keywords.Has(model.KeywordTrample) {
		t.Errorf("Somberwald Alpha has keywords %v, want trample", o.Keywords)
	}
}
