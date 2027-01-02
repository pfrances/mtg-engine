package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestOhranFrostfangGivesAttackersDeathtouchAndDraws checks "Attacking creatures you control have deathtouch." and
// "Whenever a creature you control deals combat damage to a player, draw a card.".
func TestOhranFrostfangGivesAttackersDeathtouchAndDraws(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Ohran Frostfang", "Grizzly Bears")...))
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	if !mustObject(t, g, bears).Keywords.Has(model.KeywordDeathtouch) {
		t.Errorf("the attacking Grizzly Bears has no deathtouch")
	}
	if mustPermanentNamed(t, g, 0, "Ohran Frostfang").Keywords.Has(model.KeywordDeathtouch) {
		t.Errorf("the Frostfang, not attacking, has deathtouch")
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1", got)
	}
}

func TestOhranFrostfangLeavesAloneAnOpponentsAttacker(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 2, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: with(opponents("Grizzly Bears"), "Ohran Frostfang"),
	})
	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID

	mustPassTo(t, g, 2, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, the Grizzly Bears) returned unexpected error: %v", err)
	}

	if mustObject(t, g, bears).Keywords.Has(model.KeywordDeathtouch) {
		t.Errorf("the opponent's attacking Grizzly Bears has deathtouch")
	}
	mustPassTo(t, g, 2, model.StepPostcombatMain)
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0", got)
	}
}
