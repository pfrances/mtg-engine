package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule508_7c_OnlyOpponentsOfTheAttackersControllerAreReselected checks 508.7, 508.7c: player 1, reselecting what player 0's Grizzly Bears attacks, is offered
// the opponents of player 0, themself among them, and their planeswalkers.
func TestRule508_7c_OnlyOpponentsOfTheAttackersControllerAreReselected(t *testing.T) {
	t.Parallel()

	var offered []engine.Option
	chooser := picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionChooseAttacked {
			offered = c.Options
		}
		return nil
	}}
	g := newPlayerGame(t, 0, chooser, redirect(), jaceBeleren())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker, other := putWalker(g, 2, jace, 5), putWalker(g, 3, jace, 5)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 2, Planeswalker: walker})
	engine.Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	engine.Create(g, walker, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})

	g.PassPriority() // player 0
	mustCastWith(t, g, 1, "Test Redirect", engine.CastChoices{})
	passAll(g)

	want := []engine.Option{
		{Kind: engine.OptionKindPlayer, Player: 1},
		{Kind: engine.OptionKindPlayer, Player: 2},
		{Kind: engine.OptionKindObject, Object: walker},
		{Kind: engine.OptionKindPlayer, Player: 3},
		{Kind: engine.OptionKindObject, Object: other},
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
	chooser := picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionChooseAttacked {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Object == walker })}
	}}
	g := newPlayerGame(t, 0, chooser, redirect(), jaceBeleren())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker = putWalker(g, 2, jace, 5)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 2, Planeswalker: walker})
	engine.Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})
	engine.Create(g, walker, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{model.GainControl{}}})

	g.PassPriority() // player 0
	mustCastWith(t, g, 1, "Test Redirect", engine.CastChoices{})
	passAll(g)
	mustPassUntil(t, g, g.Turn(), model.StepPostcombatMain)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty = %d, want 3", got)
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
