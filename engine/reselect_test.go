package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule508_7c_OnlyOpponentsOfTheAttackersControllerAreReselected checks 508.7, 508.7c: player 1, reselecting what player 0's Grizzly Bears attacks, is offered
// the opponents of player 0, themself among them, and their planeswalkers.
func TestRule508_7c_OnlyOpponentsOfTheAttackersControllerAreReselected(t *testing.T) {
	t.Parallel()

	var offered []choices.Option
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseAttacked {
			offered = c.Options
		}
		return nil
	}}
	g := newPlayerGame(t, 0, chooser, redirect(), jaceBeleren())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker, other := putWalker(g, 2, jace, 5), putWalker(g, 3, jace, 5)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2, Planeswalker: walker})
	engine.Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	engine.Create(g, walker, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})

	mustPass(t, g, 0) // player 0
	mustCastWith(t, g, 1, "Test Redirect", engine.CastChoices{})
	passAll(t, g)

	want := []choices.Option{
		{Kind: choices.OptionKindPlayer, Player: 1},
		{Kind: choices.OptionKindPlayer, Player: 2},
		{Kind: choices.OptionKindObject, Object: walker},
		{Kind: choices.OptionKindPlayer, Player: 3},
		{Kind: choices.OptionKindObject, Object: other},
	}
	if !slices.Equal(offered, want) {
		t.Errorf("player 1 is offered %+v, want %+v", offered, want)
	}
}

// TestRule508_7_ACreatureWhosePlaneswalkerLeftCombatDealsDamageToTheOneReselected checks 508.7, 506.4c: player 0's Grizzly Bears, attacking nothing since the
// planeswalker it attacked left combat, deals its damage to that planeswalker once player 1 reselects it.
func TestRule508_7_ACreatureWhosePlaneswalkerLeftCombatDealsDamageToTheOneReselected(t *testing.T) {
	t.Parallel()

	var walker model.ObjectID
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseAttacked {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Object == walker })}
	}}
	g := newPlayerGame(t, 0, chooser, redirect(), jaceBeleren())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker = putWalker(g, 2, jace, 5)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2, Planeswalker: walker})
	engine.Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	engine.Create(g, walker, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})

	mustPass(t, g, 0) // player 0
	mustCastWith(t, g, 1, "Test Redirect", engine.CastChoices{})
	passAll(t, g)
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty = %d, want 3", got)
	}
}

// TestRule603_8_AStateTriggerTriggersOnAnAttackThatHoldsOnlyBetweenTwoReselections checks 603.8, 508.7a: a resolution has Grizzly Bears, attacking player 1,
// attack player 2 and then player 1 again, which leaves waiting the ability of player 2's permanent that triggers while a creature is attacking them.
func TestRule603_8_AStateTriggerTriggersOnAnAttackThatHoldsOnlyBetweenTwoReselections(t *testing.T) {
	t.Parallel()

	attacked := func(v model.View) bool {
		return slices.ContainsFunc(v.Permanents(model.ObjectFilter{Attacking: true}), func(id model.ObjectID) bool {
			p, ok := v.PlayerAttackedBy(id)
			return ok && p == v.You()
		})
	}
	whileAttacked := model.Permanent(model.CopiableValues{
		Name:      "While Attacked",
		Types:     model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(model.State(attacked), model.Do(func(model.Ctx) {}))},
	})
	there := []model.PlayerID{2, 1} // whom player 0 reselects, one reselection after the other
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseAttacked {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Player == there[0] })}
	}}
	g := newPlayerGame(t, 0, chooser, whileAttacked)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "While Attacked")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		for range 2 {
			ctx.ReselectAttack(bears)
			there = append(there[1:], there[0])
		}
	}))
	passAll(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d though Grizzly Bears attacks player 1 again, want 1", got)
	}
}

// TestRule603_8_AStateTriggerDoesntTriggerOnAStateNeverHeldBetweenTwoSimultaneousReselections checks 603.8, 608.2f: a resolution swaps whom the two Grizzly Bears
// attack, all at once, so player 2 is never attacked by both and their permanent that triggers while two creatures are attacking them doesn't.
func TestRule603_8_AStateTriggerDoesntTriggerOnAStateNeverHeldBetweenTwoSimultaneousReselections(t *testing.T) {
	t.Parallel()

	attackedByTwo := func(v model.View) bool {
		attackers := 0
		for _, id := range v.Permanents(model.ObjectFilter{Attacking: true}) {
			if p, ok := v.PlayerAttackedBy(id); ok && p == v.You() {
				attackers++
			}
		}
		return attackers >= 2
	}
	whileAttackedByTwo := model.Permanent(model.CopiableValues{
		Name:      "While Attacked By Two",
		Types:     model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Whenever(model.State(attackedByTwo), model.Do(func(model.Ctx) {}))},
	})
	var first, second model.ObjectID
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseAttacked {
			return nil
		}
		there := map[model.ObjectID]model.PlayerID{first: 2, second: 1}[c.Object]
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Player == there })}
	}}
	g := newPlayerGame(t, 0, chooser, whileAttackedByTwo)
	first = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	second = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "While Attacked By Two")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: first, Defender: 1}, model.Attack{Attacker: second, Defender: 2})

	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) {
		ctx.ReselectAttack(first, second)
	}))
	passAll(t, g)

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q though player 2 was never attacked by two creatures, want it empty", got)
	}
}

// redirect returns an instant that has you reselect what each attacking creature attacks, if you will.
func redirect() *model.OracleCard {
	return instant("Test Redirect", model.Do(func(ctx model.Ctx) {
		for _, id := range ctx.Permanents(model.ObjectFilter{Attacking: true}) {
			ctx.ReselectAttack(id)
		}
	}))
}
