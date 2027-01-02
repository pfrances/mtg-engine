package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule707_10_ACopyOfATriggeredAbilityHasTheChoicesMadeForTheOriginal checks 707.10: the copy of the enters ability of a creature cast with X equal to 2 has that X.
func TestRule707_10_ACopyOfATriggeredAbilityHasTheChoicesMadeForTheOriginal(t *testing.T) {
	t.Parallel()

	hydra := model.Permanent(model.CopiableValues{
		Name: "Hydra", Types: model.NewTypeSet(model.CardTypeCreature), ManaCost: model.ManaCost{X: 1}, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(ctx.X(), ctx.You()) }))},
	})
	g := mustCopyAbilityStart(t, []string{"Hydra", "Twin"}, []string{"Plains", "Plains"}, hydra, copyAbility(model.TargetTriggeredAbility(model.ObjectFilter{})))
	life := g.Life(0)
	mustCastID(t, g, 0, inHand(t, g, 0, "Hydra"), engine.CastChoices{X: 2})
	passAll(g)

	mustCastID(t, g, 0, inHand(t, g, 0, "Twin"), engine.CastChoices{Targets: [][]model.Target{{{Object: g.Stack()[0]}}}})
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+4; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule707_10_AnActivatedAbilityIsCopiedToo checks 707.10 and 707.10c for an activated ability, which has no triggering: the copy is given the other player as its target.
func TestRule707_10_AnActivatedAbilityIsCopiedToo(t *testing.T) {
	t.Parallel()

	font := model.Permanent(model.CopiableValues{
		Name: "Font", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{Effect: model.On(model.TargetAPlayer(), gainALife)}},
	})
	g := mustCopyAbilityStart(t, []string{"Twin"}, []string{"Font"}, font, copyAbility(model.TargetAbility(model.ObjectFilter{})))
	id := g.Permanents(0)[0]
	life := g.Life(0)
	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}

	mustCastID(t, g, 0, inHand(t, g, 0, "Twin"), engine.CastChoices{Targets: [][]model.Target{{{Object: g.Stack()[0]}}}})
	mustResolveStack(t, g)

	if got, want := [2]int{g.Life(0), g.Life(1)}, [2]int{life + 1, life + 1}; got != want {
		t.Errorf("Life(0), Life(1) = %v, want %v", got, want)
	}
}

// TestRule707_10b_ACopyOfAnAbilityCountsAsThatAbilityResolving checks 707.10b: an ability that gains as much life as the times it has resolved this turn
// gains 1, then 2 as its copy and the original resolve.
func TestRule707_10b_ACopyOfAnAbilityCountsAsThatAbilityResolving(t *testing.T) {
	t.Parallel()

	tally := testCreature("Tally", model.Whenever(model.Enters(model.This()),
		model.Do(func(model.Ctx) {}).ThenCountingResolutions(func(ctx model.Ctx, times int) { ctx.GainLife(times, ctx.You()) })))
	g := mustCopyAbilityStart(t, []string{"Tally", "Twin"}, nil, tally, copyAbility(model.TargetTriggeredAbility(model.ObjectFilter{})))
	life := g.Life(0)
	mustCast(t, g, 0, "Tally")
	passAll(g)

	mustCastID(t, g, 0, inHand(t, g, 0, "Twin"), engine.CastChoices{Targets: [][]model.Target{{{Object: g.Stack()[0]}}}})
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+3; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule610_3b_ACopyOfATriggeredAbilityWatchesForTheEventSinceTheOriginalTriggered checks 610.3b: an opponent becomes the monarch with an enters ability on the stack,
// which exiles another creature until one does, so a copy made afterwards exiles nothing either.
func TestRule610_3b_ACopyOfATriggeredAbilityWatchesForTheEventSinceTheOriginalTriggered(t *testing.T) {
	t.Parallel()

	jailer := testCreature("Jailer", model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(model.ObjectFilter{Another: true}),
		func(ctx model.Ctx, targets []model.ObjectID) { ctx.ExileUntilOpponentBecomesMonarch(targets...) })))
	crown := instant("Crown", model.Do(crownPlayer1))
	g := mustCopyAbilityStart(t, []string{"Jailer", "Crown", "Twin"}, []string{"Idle"},
		jailer, crown, testCreature("Idle"), copyAbility(model.TargetTriggeredAbility(model.ObjectFilter{})))
	mustCast(t, g, 0, "Jailer")
	passAll(g)
	ability := g.Stack()[0]
	mustCast(t, g, 0, "Crown")
	passAll(g)

	mustCastID(t, g, 0, inHand(t, g, 0, "Twin"), engine.CastChoices{Targets: [][]model.Target{{{Object: ability}}}})
	mustResolveStack(t, g)

	if got := len(g.Permanents(0)); got != 2 {
		t.Errorf("len(Permanents(0)) = %d, want 2: the other creature stays", got)
	}
}

// mustCopyAbilityStart is player 0's main phase with the cards in their hand and the permanents on their battlefield, of the test's own cards and the catalog's.
func mustCopyAbilityStart(t *testing.T, hand, battlefield []string, cards ...*model.OracleCard) *engine.Game {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Hand: hand}, {Life: 20}}}
	for _, name := range battlefield {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, cards...)}, s)
}

// gainALife is the effect of "target player gains 1 life".
func gainALife(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(1, players[0]) }

// copyAbility is Twin, an instant that copies the ability it targets.
func copyAbility(target model.Targets[model.ObjectID]) *model.OracleCard {
	return instant("Twin", model.On(target, func(ctx model.Ctx, targets []model.ObjectID) {
		for _, id := range targets {
			ctx.CopyAbilityWithNewTargets(id)
		}
	}))
}
