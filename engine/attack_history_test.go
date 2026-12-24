package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule508_6_AttackingAPlaneswalkerIsNotAttackingItsController checks 508.6: player 1's Kurn attacks the Jace Beleren player 0 controls as their two Grizzly Bears attack player 2,
// so Kurn finds one player attacked, and player 1 loses 1 life.
func TestRule508_6_AttackingAPlaneswalkerIsNotAttackingItsController(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, jaceBeleren())
	kurn, bears, walker := engine.PutOntoBattlefield(g, 1, "Kurn, Son of Mogh"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putWalker(g, 0, jace, 5)
	mustReachDeclareAttackers(t, g)
	others := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustDeclareAttackers(t, g, engine.Attack{Attacker: kurn, Defender: 0, Planeswalker: walker},
		engine.Attack{Attacker: bears, Defender: 2}, engine.Attack{Attacker: others, Defender: 2})
	passAll(g) // Kurn's trigger

	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
}

// TestRule611_3a_AStaticAbilityReadsTheAttacksDeclared checks 611.3a: a static ability reading what was attacked through model.View applies anew as attackers are declared,
// here by a vigilant creature, which attacking doesn't tap. Another player's Chronicler counts what that player attacked, which is nothing.
func TestRule611_3a_AStaticAbilityReadsTheAttacksDeclared(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, chronicler(model.View.PlayersAttackedThisTurn))
	id, another := engine.PutOntoBattlefield(g, 1, "Chronicler"), engine.PutOntoBattlefield(g, 0, "Chronicler")
	mustReachDeclareAttackers(t, g)
	if got := g.Power(id); got != 0 {
		t.Errorf("Power() before attacking = %d, want 0", got)
	}
	mustDeclareAttackers(t, g, engine.Attack{Attacker: id, Defender: 2})

	if got := g.Power(id); got != 1 {
		t.Errorf("Power() once it attacked = %d, want 1", got)
	}
	if got := g.Power(another); got != 0 {
		t.Errorf("Power() of another player's = %d, want 0", got)
	}
}

// TestRule611_3a_AStaticAbilityForgetsTheCombatThatEnded checks 611.3a as a combat ends (511.3): a static ability reading what was attacked this combat applies anew.
func TestRule611_3a_AStaticAbilityForgetsTheCombatThatEnded(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, chronicler(model.View.PlayersAttackedThisCombat))
	id := engine.PutOntoBattlefield(g, 1, "Chronicler")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: id, Defender: 2})
	if got := g.Power(id); got != 1 {
		t.Errorf("Power() once it attacked = %d, want 1", got)
	}
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got := g.Power(id); got != 0 {
		t.Errorf("Power() after combat = %d, want 0", got)
	}
}

// chronicler is a vigilant creature whose static ability makes its power the count of players its controller attacked, as attacked reads it.
// It is made up: no printed card has a static ability that reads that count.
func chronicler(attacked func(model.View, model.PlayerID) int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Chronicler", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Keywords: model.NewKeywordSet(model.KeywordVigilance),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
			Mods: []model.Mod{model.SetPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
				return model.PT{Power: attacked(v, v.You()), Toughness: 1}
			})}},
		}}},
	})
}
