package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_2d_AnAbilityATriggeringLandCausesTriggersAnAdditionalTimeForEachSuchEffect checks 603.2d for "if a land entering causes a triggered ability of a
// permanent you control to trigger, that ability triggers an additional time".
func TestRule603_2d_AnAbilityATriggeringLandCausesTriggersAnAdditionalTimeForEachSuchEffect(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		// yours and theirs are what player 0 and player 1 control as the card of enters enters under player 0's control.
		yours, theirs []string
		enters        []string
		want          int // the life player 0 and player 1 gain together
	}{
		{"a land entering", []string{"Echo", "Landfall"}, nil, []string{"Forest"}, 2},
		{"two such effects", []string{"Echo", "Echo", "Landfall"}, nil, []string{"Forest"}, 3},
		{"no such effect", []string{"Landfall"}, nil, []string{"Forest"}, 1},
		{"the land's own ability", []string{"Echo"}, nil, []string{"Grove"}, 2},
		{"another permanent than a land entering", []string{"Echo", "Greeter"}, nil, []string{"Landfall"}, 1},
		{"the ability of a permanent another player controls", []string{"Echo"}, []string{"Landfall"}, []string{"Forest"}, 1},
		{"a land and then another permanent entering at once", []string{"Echo", "Census"}, nil, []string{"Forest", "Idle"}, 3},
		{"another permanent and then a land entering at once", []string{"Echo", "Census"}, nil, []string{"Idle", "Forest"}, 3},
		{"the effect of another player", []string{"Landfall"}, []string{"Echo"}, []string{"Forest"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustEchoGame(t)
			for _, name := range tc.yours {
				engine.PutOntoBattlefield(g, 0, name)
			}
			for _, name := range tc.theirs {
				engine.PutOntoBattlefield(g, 1, name)
			}
			life := g.Life(0) + g.Life(1)

			mustEnter(t, g, tc.enters...)

			if got, want := g.Life(0)+g.Life(1), life+tc.want; got != want {
				t.Errorf("the players' life = %d, want %d, 1 for each time an ability triggered", got, want)
			}
		})
	}
}

// TestRule603_2d_TheEffectEnteringWithTheLandCounts checks 603.2d, 603.6a: the permanents that are there once the lands have entered are those whose abilities trigger.
func TestRule603_2d_TheEffectEnteringWithTheLandCounts(t *testing.T) {
	t.Parallel()

	g := mustEchoGame(t)
	engine.PutOntoBattlefield(g, 0, "Landfall")
	life := g.Life(0)

	mustEnter(t, g, "Echo", "Forest")

	if got, want := g.Life(0), life+2; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule603_2d_ADelayedTriggeredAbilityTriggersOnce checks 603.2d: it isn't an ability of the permanent that created it.
func TestRule603_2d_ADelayedTriggeredAbilityTriggersOnce(t *testing.T) {
	t.Parallel()

	delay := instant("Delay", model.Do(func(ctx model.Ctx) {
		ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Enters(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})), gainLife(1)))
	}))
	g := mustEchoGame(t, delay)
	engine.PutOntoBattlefield(g, 0, "Echo")
	mustCastWith(t, g, 0, "Delay", engine.CastChoices{})
	mustResolveStack(t, g)
	life := g.Life(0)

	mustEnter(t, g, "Forest")

	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule603_2d_AnAbilityOfACardInAGraveyardTriggersOnce checks 603.2d for "a triggered ability of a permanent": the card isn't one, even for an effect that
// says nothing else about it.
func TestRule603_2d_AnAbilityOfACardInAGraveyardTriggersOnce(t *testing.T) {
	t.Parallel()

	g := mustEchoGame(t)
	engine.PutOntoBattlefield(g, 0, "Chorus")
	engine.PutInGraveyard(g, 0, "Shade")
	life := g.Life(0)

	mustEnter(t, g, "Forest")

	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule603_2d_ALandEnteringAnotherZoneTriggersOnce checks 603.2d for "if a land entering causes": it is the battlefield it enters (603.6a).
func TestRule603_2d_ALandEnteringAnotherZoneTriggersOnce(t *testing.T) {
	t.Parallel()

	g := mustEchoGame(t)
	engine.PutOntoBattlefield(g, 0, "Echo")
	engine.PutOntoBattlefield(g, 0, "Mourner")
	engine.PutInHand(g, 0, "Forest")
	life := g.Life(0)

	mustCastWith(t, g, 0, "Bury", engine.CastChoices{})
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// mustEnter has player 0 put new cards of those names onto the battlefield at once, and resolves what that triggers.
func mustEnter(t *testing.T, g *engine.Game, names ...string) {
	t.Helper()

	engine.PutInHand(g, 0, names...)
	mustCastWith(t, g, 0, "All At Once", engine.CastChoices{})
	mustResolveStack(t, g)
}

// mustEchoGame is a game in player 0's main phase with the cards of the tests of 603.2d and those given: Echo has the effect, Chorus has it for the permanents of every player, Landfall gains 1 life
// whenever a land enters, Greeter whenever a creature does, Census whenever a permanent does, Shade as Landfall but from a graveyard, Mourner whenever a
// land is put into a graveyard, and Grove, a land, as it enters. Idle does nothing; All At Once and Bury move the cards of the hand.
func mustEchoGame(t *testing.T, more ...*model.OracleCard) *engine.Game {
	t.Helper()

	lands := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
	echo := model.Permanent(model.CopiableValues{
		Name: "Echo", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Controller: model.You()}},
			Mod:   model.AdditionalTriggerOnEntering{Entering: lands},
		}}}}},
	})
	chorus := model.Permanent(model.CopiableValues{
		Name: "Chorus", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AdditionalTriggerOnEntering{Entering: lands}}}}}},
	})
	grove := model.Permanent(model.CopiableValues{
		Name: "Grove", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), gainLife(1))},
	})
	landfall := testCreature("Landfall", model.Whenever(model.Enters(model.A(lands)), gainLife(1)))
	greeter := testCreature("Greeter", model.Whenever(model.Enters(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), gainLife(1)))
	all := instant("All At Once", model.Do(func(ctx model.Ctx) {
		ctx.PutOntoBattlefield(model.Entering{}, ctx.Hand(ctx.You(), model.ObjectFilter{})...)
	}))
	census := testCreature("Census", model.Whenever(model.Enters(model.A(model.ObjectFilter{})), gainLife(1)))
	shade := testCreature("Shade", model.Whenever(model.Enters(model.A(lands)), gainLife(1)).FunctioningIn(model.ZoneGraveyard))
	mourner := testCreature("Mourner", model.Whenever(model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneGraveyard && lands.Matches(v, v.Object(e.Object))
	}), gainLife(1)))
	bury := instant("Bury", model.Do(func(ctx model.Ctx) {
		ctx.PutIntoGraveyard(ctx.Hand(ctx.You(), model.ObjectFilter{})...)
	}))
	return mustCopyGame(t, append(more, all, bury, chorus, echo, grove, landfall, greeter, census, shade, mourner, testCreature("Idle"))...)
}
