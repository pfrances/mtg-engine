package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// orcishOriflamme is an enchantment whose static ability reads whether a creature is attacking for as long as it is on the battlefield.
func orcishOriflamme() *model.OracleCard {
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Attacking: true, Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name: "Orcish Oriflamme", ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:    "Attacking creatures you control get +1/+0.",
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: yours}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}}}}},
	})
}

// newAttackedUnderOriflamme has player 0 attack player 1 with their Grizzly Bears while player 0 and player 2 each have an Orcish Oriflamme on the battlefield.
func newAttackedUnderOriflamme(t *testing.T) (*engine.Game, model.ObjectID) {
	t.Helper()

	g := newPlayerGame(t, 0, nil, orcishOriflamme())
	engine.PutOntoBattlefield(g, 0, "Orcish Oriflamme")
	engine.PutOntoBattlefield(g, 2, "Orcish Oriflamme")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	if got := g.Power(bears); got != 2 {
		t.Fatalf("Power(Grizzly Bears) = %d before it attacks, want 2", got)
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	if got := g.Power(bears); got != 3 {
		t.Fatalf("Power(Grizzly Bears) = %d as it attacks, want 3 (508.1k)", got)
	}
	return g, bears
}

// TestRule508_1k_ACreatureIsAttackingUntilTheCombatPhaseEnds checks 508.1k, 511.3: the declared attacker is attacking through the end of combat step, and no longer after it.
func TestRule508_1k_ACreatureIsAttackingUntilTheCombatPhaseEnds(t *testing.T) {
	t.Parallel()

	g, bears := newAttackedUnderOriflamme(t)
	mustPassUntil(t, g, 1, model.StepEndOfCombat)
	if got := g.Power(bears); got != 3 {
		t.Errorf("Power(Grizzly Bears) = %d in the end of combat step, want 3: it is still attacking", got)
	}
	passAll(t, g)
	if got := g.Power(bears); got != 2 {
		t.Errorf("Power(Grizzly Bears) = %d after combat, want 2: no creature is attacking", got)
	}
}

// TestRule506_4_AnAttackerThatChangesControllersIsNoLongerAttacking checks 506.4, 508.1k, 613.1b: player 2 gains control of player 0's attacking Grizzly Bears, which stops being
// an attacking creature, for the static abilities that read it too.
func TestRule506_4_AnAttackerThatChangesControllersIsNoLongerAttacking(t *testing.T) {
	t.Parallel()

	g, bears := newAttackedUnderOriflamme(t)
	engine.Create(g, bears, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})
	mustPass(t, g, 0)
	if got := g.Power(bears); got != 2 {
		t.Errorf("Power(Grizzly Bears) = %d under player 2's control, want 2: it left combat", got)
	}
}

// TestRule608_2b_ATargetThatStoppedAttackingIsIllegal checks 608.2b, 506.4: the target of Duelist's Heritage's ability leaves combat, as player 2 gains control of it, before the
// ability resolves, so it gets nothing.
func TestRule608_2b_ATargetThatStoppedAttackingIsIllegal(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil)
	engine.PutOntoBattlefield(g, 0, "Duelist's Heritage")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	if len(g.Stack()) != 1 {
		t.Fatalf("Stack() holds %d abilities, want Duelist's Heritage's", len(g.Stack()))
	}
	engine.Create(g, bears, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})
	resolveStack(t, g)

	if card, _ := g.Object(bears); card.Keywords.Has(model.KeywordDoubleStrike) {
		t.Error("Grizzly Bears have double strike, want none: they were no attacking creature as the ability resolved")
	}
}
