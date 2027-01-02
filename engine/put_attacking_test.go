package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule508_4_ACreaturePutAttackingStaysAttackingThroughTheDeclaration checks 508.4, 508.4c: a Grizzly Bears put onto the battlefield attacking in the beginning
// of combat step attacks the player its controller chooses, summoning sick as it is, and is still attacking him once the other attackers are declared.
func TestRule508_4_ACreaturePutAttackingStaysAttackingThroughTheDeclaration(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newPlayerGame(t, 0, attackingChooser(2, false, &asked), ambush())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	passAll(t, g) // precombat main
	mustResolveAmbush(t, g, 0, "Test Ambush")
	passAll(t, g) // beginning of combat
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := lives(g), []int{40, 38, 38, 40}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
}

// TestRule508_8_ACreaturePutAttackingHasTheCombatDamageStepHappen checks 508.8: with no creature declared as an attacker, the one put onto the battlefield attacking
// has the declare blockers and combat damage steps happen.
func TestRule508_8_ACreaturePutAttackingHasTheCombatDamageStepHappen(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newPlayerGame(t, 0, attackingChooser(2, false, &asked), ambush())
	passAll(t, g) // precombat main
	mustResolveAmbush(t, g, 0, "Test Ambush")
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := g.Life(2), 38; got != want {
		t.Errorf("Life(2) = %d, want %d", got, want)
	}
}

// TestRule508_4d_ACreaturePutAttackingOnceBlockersAreDeclaredIsUnblocked checks 506.3d, 508.4d: put in the declare blockers step, it attacks unblocked.
func TestRule508_4d_ACreaturePutAttackingOnceBlockersAreDeclaredIsUnblocked(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newPlayerGame(t, 0, attackingChooser(2, false, &asked), ambush())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g) // declare attackers
	mustResolveAmbush(t, g, 0, "Test Ambush")
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := lives(g), []int{40, 38, 38, 40}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
}

// TestRule508_4_ACreaturePutAttackingCanAttackAPlaneswalker checks 508.4: its controller may have it attack a planeswalker a defending player controls.
func TestRule508_4_ACreaturePutAttackingCanAttackAPlaneswalker(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newPlayerGame(t, 0, attackingChooser(3, true, &asked), ambush(), jaceBeleren())
	walker := putWalker(g, 3, jace, 5)
	passAll(t, g) // precombat main
	mustResolveAmbush(t, g, 0, "Test Ambush")
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := g.Counters(walker, model.CounterKindLoyalty), 3; got != want {
		t.Errorf("loyalty counters on Jace Beleren = %d, want %d", got, want)
	}
}

// TestRule509_3g_ACreaturePutAttackingTriggersAsItIsNotBlocked checks 509.3g: "whenever this attacks and isn't blocked" triggers for a creature that was never
// declared as an attacker.
func TestRule509_3g_ACreaturePutAttackingTriggersAsItIsNotBlocked(t *testing.T) {
	t.Parallel()

	prowler := model.Permanent(model.CopiableValues{Name: "Test Prowler", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.AttacksAndIsntBlocked(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(3, ctx.You()) }))},
	})
	asked := 0
	g := newPlayerGame(t, 0, attackingChooser(2, false, &asked), ambush(), prowler)
	passAll(t, g) // precombat main
	engine.PutInHand(g, 0, "Test Prowler")
	mustResolveAmbush(t, g, 0, "Test Ambush")
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := g.Life(0), 43; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule506_3_WhatNeverAttacksIsNotAsked checks 506.3a, 506.3b, 508.4: a noncreature, a creature of a player other than the attacking one and a creature put
// outside the combat phase enter, but never attack.
func TestRule506_3_WhatNeverAttacksIsNotAsked(t *testing.T) {
	t.Parallel()

	relic := model.NewToken(model.NewTypeSet(model.CardTypeArtifact), 0).Named("Test Relic Token")
	relics := instant("Test Relics", model.Do(func(ctx model.Ctx) { ctx.CreateTokensAs(model.Entering{Attacking: true}, relic, 1) }))
	tests := map[string]struct {
		caster      model.PlayerID
		card, enter string
		step        model.Step // the step of player 0's turn the card is cast in
	}{
		"noncreature_token":                  {caster: 0, card: "Test Relics", enter: "Test Relic Token", step: model.StepBeginningOfCombat},
		"creature_of_a_player_not_attacking": {caster: 1, card: "Test Ambush", enter: "Grizzly Bears", step: model.StepBeginningOfCombat},
		"creature_outside_the_combat_phase":  {caster: 0, card: "Test Ambush", enter: "Grizzly Bears", step: model.StepPrecombatMain},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			asked := 0
			g := newPlayerGame(t, 0, attackingChooser(2, false, &asked), ambush(), relics)
			mustPassUntil(t, g, g.Turn(), tc.step)
			mustResolveAmbush(t, g, tc.caster, tc.card)
			mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

			if !onBattlefield(g, tc.caster, tc.enter) {
				t.Errorf("%s isn't on the battlefield", tc.enter)
			}
			if asked != 0 {
				t.Errorf("the choice of what to attack was asked %d times, want never", asked)
			}
			if got, want := lives(g), []int{40, 40, 40, 40}; !slices.Equal(got, want) {
				t.Errorf("life totals = %v, want %v", got, want)
			}
		})
	}
}

// TestRule508_4_ACreaturePutAttackingIsNotDeclared checks 508.4, 508.1a: a creature with haste put onto the battlefield attacking can't be declared as an attacker,
// and the declaration of attackers doesn't have it attack, so "whenever this attacks" doesn't trigger and the player it attacks alone isn't one its controller attacked (508.6).
func TestRule508_4_ACreaturePutAttackingIsNotDeclared(t *testing.T) {
	t.Parallel()

	raider := model.Permanent(model.CopiableValues{Name: "Test Raider", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Keywords:  model.NewKeywordSet(model.KeywordHaste),
		Abilities: []model.Ability{model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(3, ctx.You()) }))},
	})
	asked := 0
	tally := instant("Test Tally", model.Do(func(ctx model.Ctx) { ctx.GainLife(ctx.PlayersAttackedThisTurn(ctx.You()), ctx.You()) }))
	g := newPlayerGame(t, 0, attackingChooser(2, false, &asked), ambush(), raider, tally)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	passAll(t, g) // precombat main
	engine.PutInHand(g, 0, "Test Raider")
	mustResolveAmbush(t, g, 0, "Test Ambush")
	passAll(t, g) // beginning of combat

	put := mustPermanentNamed(t, g, "Test Raider")
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: put, Defender: 1}}); err == nil {
		t.Error("DeclareAttackers(0, Test Raider) returned no error, want one")
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustCastWith(t, g, 0, "Test Tally", engine.CastChoices{})
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := g.Life(0), 41; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule508_4_ACreaturePutAttackingAttacksEvenIfItsControllerChoosesNothing checks 508.4: its controller chooses what it attacks; declining isn't a choice.
func TestRule508_4_ACreaturePutAttackingAttacksEvenIfItsControllerChoosesNothing(t *testing.T) {
	t.Parallel()

	nothing := picker{pick: func(engine.PlayerView, choices.Choice) []int { return []int{} }}
	g := newPlayerGame(t, 0, nothing, ambush())
	passAll(t, g) // precombat main
	mustResolveAmbush(t, g, 0, "Test Ambush")
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := g.Life(1)+g.Life(2)+g.Life(3), 118; got != want {
		t.Errorf("life totals of the opponents = %d, want %d", got, want)
	}
}

// TestRule613_1_AnAttackingFilterAppliesToACreaturePutAttacking checks 508.4, 613.1: a static ability about attacking creatures applies to one put onto the battlefield
// attacking, what its controller looked at while choosing whom it attacks notwithstanding.
func TestRule613_1_AnAttackingFilterAppliesToACreaturePutAttacking(t *testing.T) {
	t.Parallel()

	banner := model.Permanent(model.CopiableValues{Name: "Test Banner", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Attacking: true}}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
		}}},
	})
	looking := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		v.Object(c.Object)
		return []int{0}
	}}
	g := newPlayerGame(t, 0, looking, ambush())
	engine.PutCardOntoBattlefield(g, 0, banner)
	passAll(t, g) // precombat main
	mustResolveAmbush(t, g, 0, "Test Ambush")

	o, _ := g.Object(mustPermanentNamed(t, g, "Grizzly Bears"))
	if o.Power != 3 {
		t.Errorf("power of the attacking Grizzly Bears = %d, want 3", o.Power)
	}
}

// TestRule508_4_ACreaturePutAttackingDealsDamageToAPlaneswalkerThatLeftCombatAndCameBack checks 506.4c, 508.4, 510.1b: Jace Beleren, attacked by a Grizzly Bears,
// changes controllers and comes back; a Grizzly Bears put onto the battlefield attacking it afterwards attacks it, though the first one still attacks nothing.
func TestRule508_4_ACreaturePutAttackingDealsDamageToAPlaneswalkerThatLeftCombatAndCameBack(t *testing.T) {
	t.Parallel()

	asked := 0
	g := newPlayerGame(t, 0, attackingChooser(2, true, &asked), ambush(), jaceBeleren())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := putWalker(g, 2, jace, 5)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2, Planeswalker: walker})
	engine.Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	engine.Create(g, walker, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	mustResolveAmbush(t, g, 0, "Test Ambush")
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got, want := g.Counters(walker, model.CounterKindLoyalty), 3; got != want {
		t.Errorf("loyalty counters on Jace Beleren = %d, want %d", got, want)
	}
}

// ambush returns an instant that puts every creature card in your hand onto the battlefield attacking.
func ambush() *model.OracleCard {
	return instant("Test Ambush", model.Do(func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{Attacking: true}, ctx.Hand(ctx.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
	}))
}

// attackingChooser chooses what a creature put onto the battlefield attacking attacks, the player or else their planeswalker, and counts the times it is asked.
func attackingChooser(p model.PlayerID, planeswalker bool, asked *int) engine.Chooser {
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseAttacked {
			return nil
		}
		*asked++
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool {
			if planeswalker {
				return o.Kind == choices.OptionKindObject && slices.Contains(v.Permanents(p), o.Object)
			}
			return o.Kind == choices.OptionKindPlayer && o.Player == p
		})}
	}}
}

// mustResolveAmbush has the player cast the card, which has no cost, with a Grizzly Bears in hand, and resolves it.
func mustResolveAmbush(t *testing.T, g *engine.Game, p model.PlayerID, name string) {
	t.Helper()

	engine.PutInHand(g, p, "Grizzly Bears")
	for q := g.ActivePlayer(); q != p; q = (q + 1) % model.PlayerID(g.PlayerCount()) {
		mustPass(t, g, 0)
	}
	mustCastWith(t, g, p, name, engine.CastChoices{})
	passAll(t, g)
}

func lives(g *engine.Game) []int {
	all := make([]int, g.PlayerCount())
	for p := range all {
		all[p] = g.Life(model.PlayerID(p))
	}
	return all
}
