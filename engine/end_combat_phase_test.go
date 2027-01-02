package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The printed cards that end the combat phase, such as Mandate of Peace, do nothing else by which the steps of 725.2 could be told apart, so these tests build their own.

// TestRule725_2a_TriggeredAbilitiesWaitingAsTheCombatPhaseEndsCease checks 725.2a: an ability that triggered before the process began, waiting to be put on the stack, ceases to exist.
func TestRule725_2a_TriggeredAbilitiesWaitingAsTheCombatPhaseEndsCease(t *testing.T) {
	t.Parallel()

	g := mustEndCombatWith(t, func(ctx model.Ctx) {
		ctx.Destroy(ctx.Permanents(bearFilter)...)
		ctx.EndCombatPhase()
	})

	if s, n, life := g.Step(), len(g.Stack()), g.Life(1); s != model.StepPostcombatMain || n != 0 || life != 20 {
		t.Errorf("step = %v with %d on the stack and player 1 at %d life, want PostcombatMain with nothing and 20", s, n, life)
	}
}

// TestRule725_2f_AbilitiesTriggeringWhileTheCombatPhaseEndsGoOnTheStackInTheNextPhase checks 725.2c and 725.2f: the state-based actions of the process destroy the creature with
// lethal damage, and the ability this triggers is put on the stack once the next phase has begun.
func TestRule725_2f_AbilitiesTriggeringWhileTheCombatPhaseEndsGoOnTheStackInTheNextPhase(t *testing.T) {
	t.Parallel()

	g := mustEndCombatWith(t, func(ctx model.Ctx) {
		ctx.Damage(ctx.Source(), 2, model.RecipientObjects(ctx.Permanents(bearFilter)...)...)
		ctx.EndCombatPhase()
	})

	if s, n, dead := g.Step(), len(g.Stack()), names(g, g.Graveyard(0)); s != model.StepPostcombatMain || n != 1 || !slices.Contains(dead, "Grizzly Bears") {
		t.Errorf("step = %v with %d on the stack and %q in the graveyard, want PostcombatMain with the Cutthroat's ability and Grizzly Bears", s, n, dead)
	}
}

// TestRule725_2b_AnAbilityEndingTheCombatPhaseCeasesToExist checks 725.2b: the ability resolving is an object on the stack, and not a card, so it ceases to exist.
func TestRule725_2b_AnAbilityEndingTheCombatPhaseCeasesToExist(t *testing.T) {
	t.Parallel()

	ender := model.Permanent(model.CopiableValues{Name: "Test Ender", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{
		model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.EndCombatPhase() })},
	}})
	g := mustStartInCombat(t, ender, "Test Ender")
	if err := g.DeclareAttackers(0, nil); err != nil {
		t.Fatalf("DeclareAttackers(0, nil) returned unexpected error: %v", err)
	}

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, "Test Ender"), 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Ender) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if s, stack, exiled := g.Step(), g.Stack(), g.Exile(); s != model.StepPostcombatMain || len(stack) != 0 || len(exiled) != 0 {
		t.Errorf("step = %v with %d on the stack and %d in exile, want PostcombatMain with neither", s, len(stack), len(exiled))
	}
}

// TestRule725_2d_CreaturesAreRemovedFromCombatAsTheCombatPhaseEnds checks 725.2d and 500.5: no creature attacks in the next phase, and mana unspent is lost as the phase ends.
func TestRule725_2d_CreaturesAreRemovedFromCombatAsTheCombatPhaseEnds(t *testing.T) {
	t.Parallel()

	attacking := -1
	count := testInstant("Test Count", func(ctx model.Ctx) { attacking = len(ctx.Permanents(model.ObjectFilter{Attacking: true})) })
	end := testInstant("Test Sudden End", func(ctx model.Ctx) { ctx.EndCombatPhase() })
	g := mustStartInCombat(t, model.Permanent(model.CopiableValues{Name: "Test Relic", Types: model.NewTypeSet(model.CardTypeArtifact)}))
	bears := mustPermanentNamed(t, g, "Grizzly Bears")
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	engine.AddMana(g, 0, model.ColorWhite)

	mustCastFree(t, g, end)
	mana := g.ManaInPool(0, model.ColorWhite)
	mustCastFree(t, g, count)

	if s := g.Step(); s != model.StepPostcombatMain || attacking != 0 || mana != 0 {
		t.Errorf("step = %v with %d attacking creatures and %d white mana in the pool, want PostcombatMain with neither", s, attacking, mana)
	}
}

// TestRule725_2g_OutsideACombatPhaseNothingHappens checks 725.2g: an effect ending the combat phase in a main phase exiles nothing and ends no phase.
func TestRule725_2g_OutsideACombatPhaseNothingHappens(t *testing.T) {
	t.Parallel()

	spell := testInstant("Test Sudden End", func(ctx model.Ctx) { ctx.EndCombatPhase() })
	g := mustStartInCombat(t, spell)
	if err := g.DeclareAttackers(0, nil); err != nil {
		t.Fatalf("DeclareAttackers(0, nil) returned unexpected error: %v", err)
	}
	mustPassUntil(t, g, 3, model.StepPostcombatMain)

	mustCastFree(t, g, spell)

	if s, exiled := g.Step(), g.Exile(); s != model.StepPostcombatMain || len(exiled) != 0 {
		t.Errorf("step = %v with %d in exile, want PostcombatMain with none", s, len(exiled))
	}
}

// TestRule104_1_AGameOverAsTheCombatPhaseEndsDoesNotGoOn checks 104.1: a game that the state-based actions of the process end (725.2c), or that the effect ends once the phase has,
// begins no phase after it.
func TestRule104_1_AGameOverAsTheCombatPhaseEndsDoesNotGoOn(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		effect func(model.Ctx)
	}{
		{"state_based_actions", func(ctx model.Ctx) {
			ctx.LoseLife(20, ctx.Opponents()...)
			ctx.EndCombatPhase()
		}},
		{"the_effect", func(ctx model.Ctx) {
			ctx.EndCombatPhase()
			ctx.WinGame(ctx.You())
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustEndCombatWith(t, tc.effect)

			if s, over := g.Step(), g.IsOver(); s != model.StepDeclareAttackers || !over {
				t.Errorf("step = %v, game over = %t, want DeclareAttackers in a game over", s, over)
			}
		})
	}
}

// bearFilter matches Grizzly Bears, alone among the permanents of these tests.
var bearFilter = model.ObjectFilter{Subtypes: model.ListOf("Bear")} //nolint:gochecknoglobals // a read-only filter

// testInstant returns an instant of no cost with the effect.
func testInstant(name string, effect func(model.Ctx)) *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: name, Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(effect)}}})
}

// mustStartInCombat starts in player 0's declare attackers step, player 0 controlling Grizzly Bears, Zulaport Cutthroat and the named permanents, of the card built.
func mustStartInCombat(t *testing.T, own *model.OracleCard, permanents ...string) *engine.Game {
	t.Helper()

	start := engine.Start{
		Turn: 3, Step: model.StepDeclareAttackers,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Zulaport Cutthroat"}},
	}
	for _, name := range permanents {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: name})
	}
	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, own)}, start)
}

// mustEndCombatWith has player 0 declare no attacker, then cast an instant with the effect, which resolves.
func mustEndCombatWith(t *testing.T, effect func(model.Ctx)) *engine.Game {
	t.Helper()

	spell := testInstant("Test Combat Ender", effect)
	g := mustStartInCombat(t, spell)
	if err := g.DeclareAttackers(0, nil); err != nil {
		t.Fatalf("DeclareAttackers(0, nil) returned unexpected error: %v", err)
	}
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, spell), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Test Combat Ender) returned unexpected error: %v", err)
	}
	passRound(t, g) // the spell alone resolves: what it has waiting stays where it is
	return g
}
